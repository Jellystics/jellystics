package router

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
)

// Concurrent settings writes must not undo each other.
func TestConcurrentConfigWritesKeepEveryChange(t *testing.T) {
	e := newRSEnv(t)
	tok := e.login(t, "alice")
	const n = 20
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(2)
		go func() {
			defer wg.Done()
			e.req("POST", "/api/keys", fmt.Sprintf(`{"name":"key-%d"}`, i), bearer(tok))
		}()
		go func() {
			defer wg.Done()
			e.req("POST", "/api/setUntrackedUsers", fmt.Sprintf(`{"userId":"u-%d"}`, i), bearer(tok))
		}()
	}
	wg.Wait()

	var keys []map[string]string
	_ = json.Unmarshal(e.req("GET", "/api/keys", "", bearer(tok)).Body.Bytes(), &keys)
	var users []string
	_ = json.Unmarshal(e.req("GET", "/api/UntrackedUsers", "", bearer(tok)).Body.Bytes(), &users)
	if len(keys) != n || len(users) != n {
		t.Errorf("kept %d/%d keys and %d/%d untracked users", len(keys), n, len(users), n)
	}
}
