package cache

// lru = least-recently-used cache
// map for O(1) key lookup with a doubly linked list for O(1)
// usage-order updates. head = most recently used item
// tail = least recently used item

var _ Cache[string, string] = (*LRU[string, string])(nil)

type LRU[K comparable, V any] struct {
	capacity int
	items    map[K]*lruNode[K, V]
	head     *lruNode[K, V]
	tail     *lruNode[K, V]
	stats    Stats
}

type lruNode[K comparable, V any] struct {
	key   K
	value V
	prev  *lruNode[K, V]
	next  *lruNode[K, V]
}

// NewLRU creates LRU cache with the given capacity
// 0 is valid
func NewLRU[K comparable, V any](capacity int) *LRU[K, V] {
	if capacity < 0 {
		capacity = 0
	}

	return &LRU[K, V]{
		capacity: capacity,
		items:    make(map[K]*lruNode[K, V]),
		stats: Stats{
			Capacity: capacity,
		},
	}
}

// Get returns the value for the key if exists
// a hit move the item to the front
func (c *LRU[K, V]) Get(key K) (V, bool) {
	node, ok := c.items[key]
	if !ok {
		c.stats.Misses++
		var zero V
		return zero, false
	}

	c.stats.Hits++
	c.moveToFront(node)
	return node.value, true
}

// insert or update the value
// new item becomes most recently used
// if insert exceeds the capacity LRU item gets evicted
func (c *LRU[K, V]) Put(key K, value V) {
	c.stats.Puts++

	if c.capacity == 0 {
		return
	}

	if node, ok := c.items[key]; ok {
		node.value = value
		c.moveToFront(node)
		return
	}

	if len(c.items) >= c.capacity {
		c.evictOldest()
	}

	node := &lruNode[K, V]{
		key:   key,
		value: value,
	}

	c.items[key] = node
	c.pushFront(node)
	c.stats.Size = len(c.items)
}

// delete removes a key if it exists
func (c *LRU[K, V]) Delete(key K) bool {
	node, ok := c.items[key]
	if !ok {
		return false
	}

	c.removeNode(node)
	delete(c.items, key)
	c.stats.Deletes++
	c.stats.Size = len(c.items)
	return true
}

// len returns curr count of items stored
func (c *LRU[K, V]) Len() int {
	return len(c.items)
}

// returns a snapshot of the cache stats
func (c *LRU[K, V]) Stats() Stats {
	c.stats.Size = len(c.items)
	c.stats.Capacity = c.capacity
	return c.stats
}

// removes all items and resets stats
func (c *LRU[K, V]) Clear() {
	c.items = make(map[K]*lruNode[K, V])
	c.head = nil
	c.tail = nil
	c.stats = Stats{
		Capacity: c.capacity,
	}
}

func (c *LRU[K, V]) pushFront(node *lruNode[K, V]) {
	node.prev = nil
	node.next = c.head

	if c.head != nil {
		c.head.prev = node
	}

	c.head = node

	if c.tail == nil {
		c.tail = node
	}
}

func (c *LRU[K, V]) moveToFront(node *lruNode[K, V]) {
	if node == c.head {
		return
	}

	c.removeNode(node)
	c.pushFront(node)
}

func (c *LRU[K, V]) removeNode(node *lruNode[K, V]) {
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		c.head = node.next
	}

	if node.next != nil {
		node.next.prev = node.prev
	} else {
		c.tail = node.prev
	}
}

func (c *LRU[K, V]) evictOldest() {
	if c.tail == nil {
		return
	}

	oldest := c.tail
	c.removeNode(oldest)
	delete(c.items, oldest.key)
	c.stats.Evictions++
	c.stats.Size = len(c.items)
}
