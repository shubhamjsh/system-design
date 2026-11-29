package LFU

import "container/list"

type Node struct {
	key       string
	value     string
	frequency int
}

type LFUCache struct {
	capacity     int
	minFrequency int
	cache        map[string]*list.Element
	frequencies  map[int]*list.List
}

func NewLFUCache(capacity int) *LFUCache {
	return &LFUCache{
		capacity:    capacity,
		cache:       make(map[string]*list.Element),
		frequencies: make(map[int]*list.List),
	}
}

func (l *LFUCache) Get(key string) (string, bool) {
	element, exists := l.cache[key]
	if !exists {
		return "", false
	}

	node := element.Value.(*Node)
	l.incrementFrequency(element)

	return node.value, true
}

func (l *LFUCache) Put(key, value string) {
	if l.capacity <= 0 {
		return
	}

	// Update existing key.
	if element, exists := l.cache[key]; exists {
		node := element.Value.(*Node)
		node.value = value
		l.incrementFrequency(element)
		return
	}

	// Evict if cache is full.
	if len(l.cache) == l.capacity {
		l.evict()
	}

	// Insert new node with frequency 1.
	node := &Node{
		key:       key,
		value:     value,
		frequency: 1,
	}

	l.add(node)
	l.minFrequency = 1
}

func (l *LFUCache) add(node *Node) {
	freq := node.frequency

	if l.frequencies[freq] == nil {
		l.frequencies[freq] = list.New()
	}

	element := l.frequencies[freq].PushFront(node)
	l.cache[node.key] = element
}

func (l *LFUCache) incrementFrequency(element *list.Element) {
	node := element.Value.(*Node)
	freq := node.frequency

	// Remove from old frequency list.
	oldList := l.frequencies[freq]
	oldList.Remove(element)

	// Delete empty frequency list.
	if oldList.Len() == 0 {
		delete(l.frequencies, freq)

		if l.minFrequency == freq {
			l.minFrequency++
		}
	}

	// Move to next frequency list.
	node.frequency++
	l.add(node)
}

func (l *LFUCache) evict() {
	freqList := l.frequencies[l.minFrequency]

	// Remove least recently used element.
	element := freqList.Back()
	node := element.Value.(*Node)

	freqList.Remove(element)
	delete(l.cache, node.key)

	if freqList.Len() == 0 {
		delete(l.frequencies, l.minFrequency)
	}
}
