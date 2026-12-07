package testsupport

import "sync"

type Failures struct {
	mu     sync.Mutex
	errors map[string]error
}

func (f *Failures) Fail(method string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.errors == nil {
		f.errors = map[string]error{}
	}
	f.errors[method] = err
}

func (f *Failures) Heal(method string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.errors, method)
}

func (f *Failures) check(method string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.errors[method]
}
