package main

import (
	"fmt"
	"time"
)

type info struct {
	id   string
	name string
}

type cache struct {
	db map[string]*info
}

func cacheManager() *cache {
	cache := &cache{
		db: make(map[string]*info),
	}
	return cache
}
func (cm *cache) Delete(id string) {
	delete(cm.db, id)
}
func (cm *cache) add(id, name string, t *time.Duration) {
	inf := &info{
		name: "sat",
		id:   "abc",
	}
	cm.db[id] = inf
	if t != nil {
		time.AfterFunc(*t, func() {
			cm.Delete(id)
		})
	}
}
func main() {
	cm := cacheManager()
	dur := 3 * time.Second
	cm.add("1", "sat", &dur)
	time.Sleep(5 * time.Second)
	for i, v := range cm.db {
		fmt.Println(i, v)
	}

}
