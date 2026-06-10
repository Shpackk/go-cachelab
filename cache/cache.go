package cache

type Cache[K comparable, V any] interface {
	Get(key K) (V, bool)
	Put(key K, value V)
	Delete(key K) bool
	Len() int
	Stats() Stats
	Clear()
}
