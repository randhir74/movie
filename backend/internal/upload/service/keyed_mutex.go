package service

import "sync"

// keyedMutex hands out one mutex per key, so appends to the same upload are
// serialized while appends to different uploads run in parallel. This is a
// single-instance guard; a multi-instance deployment needs a distributed lock
// (noted in the design, deferred past V1 dev).
type keyedMutex struct {
	guard sync.Mutex
	locks map[string]*sync.Mutex
}

func newKeyedMutex() *keyedMutex {
	return &keyedMutex{locks: make(map[string]*sync.Mutex)}
}

// lock acquires the mutex for key and returns the function that releases it.
func (k *keyedMutex) lock(key string) func() {
	k.guard.Lock()
	mutex, ok := k.locks[key]
	if !ok {
		mutex = &sync.Mutex{}
		k.locks[key] = mutex
	}
	k.guard.Unlock()

	mutex.Lock()
	return mutex.Unlock
}
