package hello

type HelloInput struct {
	Name string `query:"name" doc:"Name to greet"`
}
