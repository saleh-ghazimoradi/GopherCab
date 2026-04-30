package route

import "net/http"

type RegisterRoute struct {
	healthCheckRoute *HealthCheckRoute
}

type Option func(*RegisterRoute)

func WithHealthCheckRoute(healthCheckRoute *HealthCheckRoute) Option {
	return func(r *RegisterRoute) {
		r.healthCheckRoute = healthCheckRoute
	}
}

func (r *RegisterRoute) Register() http.Handler {
	mux := http.NewServeMux()
	r.healthCheckRoute.HealthCheckRoutes(mux)
	return mux
}

func NewRegisterRoute(opts ...Option) *RegisterRoute {
	r := &RegisterRoute{}
	for _, opt := range opts {
		opt(r)
	}
	return r
}
