package database

import "github.com/jackc/pgx/v5/pgxpool"

// Registry holds named database pools
type Registry struct {
	Pools map[string]*pgxpool.Pool
}

// NewRegistry creates an empty Registry
func NewRegistry() *Registry {
	return &Registry{Pools: make(map[string]*pgxpool.Pool)}
}

// Add registers a named pool
func (r *Registry) Add(name string, pool *pgxpool.Pool) {
	r.Pools[name] = pool
}

// Get returns a pool by name
func (r *Registry) Get(name string) *pgxpool.Pool {
	return r.Pools[name]
}

// CloseAll closes all pools
func (r *Registry) CloseAll() {
	for _, p := range r.Pools {
		if p != nil {
			p.Close()
		}
	}
}
