package app

type Handler func(*Context) error
type Middleware func(Handler) Handler
