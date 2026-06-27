package server

type Resolver struct {
	Cache *IAMCache
}

func NewResolver(cache *IAMCache) *Resolver {
	return &Resolver{Cache: cache}
}
