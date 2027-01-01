package github

import (
	"context"
	"sync"
)

// 每张表最多保留 64 个已完成对象，随读取器释放。正在加载的项可临时超过上限，以合并同键请求。
const maxCachedObjects = 64

// treeKey 的 sha 标识一棵树。提交到根树的映射另用 Revision，避免混用两类 SHA。
type treeKey struct {
	repo string // 仓库全名，隔离不同仓库中 SHA 相同的对象。
	sha  string // 根树或子树的对象 SHA，同仓多个提交可以共享。
}

// cachedRoot
// 输入：ctx 是本次查询的上下文，revision 是已通过清单检查的仓库与提交。
// 输出：根树 SHA 或读取错误。
// 逻辑简述：提交 SHA 固定证据版本，根树 SHA 用来查目录。仅取得加载权的调用才会请求提交并核对两者。
// case：Eino 提交 2a53e467 对应根树 0c804213（均只展示前八位），后者交给 cachedTree。
func (r *TreeReader) cachedRoot(ctx context.Context, revision Revision) (string, error) {
	return r.roots.get(ctx, revision, func() (string, bool, error) {
		rootSHA, err := r.rootTreeSHA(ctx, revision.Repo, revision.SHA)
		return rootSHA, err == nil, err
	})
}

// cachedTree
// 输入：ctx 是请求上下文，repo 是仓库名，treeSHA 是从提交或父树取得的树 SHA。
// 输出：只读的单层 gitTree 或读取错误。
// 逻辑简述：按仓库和树 SHA 复用已校验的目录。截断响应只供本次等待的调用处理，后续查询可重新获取。
// case：先列出 flow，再列出 flow/agent，第二次能复用根树和 flow 树，只需再读 agent 树。
func (r *TreeReader) cachedTree(ctx context.Context, repo, treeSHA string) (gitTree, error) {
	return r.trees.get(ctx, treeKey{repo: repo, sha: treeSHA}, func() (gitTree, bool, error) {
		tree, err := r.readTree(ctx, repo, treeSHA)
		return tree, !tree.truncated, err
	})
}

// objectCache 供 roots 和 trees 复用同一套逻辑，两张表各有自己的 Mutex 和容量上限。
// 锁保护查表、登记和收尾，网络请求和等待都在锁外。当前并发预算下保留简单的互斥锁，选型见 ADR-019。
type objectCache[K comparable, V any] struct {
	mu    sync.Mutex            // 保护条目查询、登记与移除，加载和等待期间不持有锁。
	items map[K]*objectEntry[V] // 按键保存进行中的加载和可复用的已完成结果。
}

// objectEntry 代表一次加载。只有登记该条目的调用能写入结果并关闭 ready。
// 拿到指针时可能还在加载，其他调用必须等 ready 关闭后才能读取其余字段。
type objectEntry[V any] struct {
	ready     chan struct{} // 只广播本次加载已结束，结果保存在下面的字段中。
	value     V             // 发布后只读，尤其不能修改 gitTree 内共享的 entries。
	err       error         // 同批调用共享的上游错误，例如 GitHub 限流。
	abandoned bool          // 结束时仍为 true 表示加载者中途退出，有效的等待者可以接手。
}

// get
// 输入：ctx 控制当前调用，key 标识对象，load 返回对象、是否值得保留以及错误。
// 输出：成功返回只读对象，失败返回零值与错误。等待者取消时不影响正在进行的加载。
// 逻辑简述：先占用键再解锁加载。同键调用等待完成信号。只保留成功、完整且未超容量的对象。
// case：A 加载时 B 也请求同一棵树。若 A 被取消，仍有效的 B 可接手加载。
func (c *objectCache[K, V]) get(ctx context.Context, key K, load func() (V, bool, error)) (V, error) {
	var zero V
	for {
		if err := ctx.Err(); err != nil {
			return zero, err
		}
		// 查找和登记在同一把锁内完成，避免两个调用都查到空值后各发一次请求。
		c.mu.Lock()
		entry := c.items[key]
		if entry == nil {
			if c.items == nil {
				c.items = make(map[K]*objectEntry[V])
			}
			// 先登记占位条目。若加载者中途取消或 panic，默认允许等待者重新竞争。
			entry = &objectEntry[V]{ready: make(chan struct{}), abandoned: true}
			c.items[key] = entry
			c.mu.Unlock()
			// 网络请求较慢，解锁后再加载，其他键可以继续查询。
			return c.fill(ctx, key, entry, load)
		}
		c.mu.Unlock()

		// 必须先解锁再等，否则 fill 无法拿锁关闭 ready。已完成的缓存项可立即通过此处。
		select {
		case <-ctx.Done():
			// 只取消自己的等待，加载者和其他等待者仍使用同一个条目。
			return zero, ctx.Err()
		case <-entry.ready:
			// 完成和取消可能同时到达。已有缓存也不能让调用方失去取消语义。
			if err := ctx.Err(); err != nil {
				return zero, err
			}
			if !entry.abandoned {
				return entry.value, entry.err
			}
			// 旧条目已移除。回到循环重新查表，多个等待者中只有一个能登记下一次加载。
		}
	}
}

// fill
// 输入：ctx 是首个请求的上下文，key 和 entry 是已登记的加载项，load 负责获取和校验。
// 输出：返回本次读取结果并唤醒同键等待者。取消或失败时返回零值和错误。
// 逻辑简述：在锁外加载，只保留完整的成功结果。用 defer 保证提前退出或 panic 也能释放等待者。
func (c *objectCache[K, V]) fill(ctx context.Context, key K, entry *objectEntry[V], load func() (V, bool, error)) (V, error) {
	// keep 表示结果完整、可供后续复用，最终是否留在表里还要看容量。
	keep := false
	defer func() {
		c.mu.Lock()
		// 表长度也包括正在加载的条目。超限时移除当前项，不淘汰已保留的对象。
		if !keep || len(c.items) > maxCachedObjects {
			// 先移除再唤醒，后来的请求可以重新加载，当前等待者仍持有原条目的指针。
			delete(c.items, key)
		}
		// close 会唤醒所有等待者，后续命中也能立即接收。发送一个值只能通知一个等待者。
		// Go 保证关闭前写入的字段对观察到通道已关闭的接收者可见，此后不再修改条目。
		close(entry.ready)
		c.mu.Unlock()
	}()
	value, complete, err := load()
	if cause := ctx.Err(); cause != nil {
		// 取消属于加载者自己。保留 abandoned=true，避免把这次取消传给仍在等待的调用。
		return entry.value, cause
	}
	// 上游错误也算本次加载的明确结果，等待者应返回相同错误，避免内部重复请求。
	entry.abandoned = false
	entry.err = err
	if err == nil {
		entry.value = value
		keep = complete
	}
	return entry.value, entry.err
}
