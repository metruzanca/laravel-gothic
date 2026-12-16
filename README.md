> **Archived:** This adapter moved to
> <https://github.com/metruzanca/gothic/tree/main/laravel> as package
> `gothiclaravel` (`github.com/metruzanca/gothic/laravel`).

# laravel-gothic

Use [gothic](https://github.com/metruzanca/gothic) views and Model-View-Update
apps in a [Laravel Go](https://laravel.com/go) application.

gothic compiles one `.gth` source into server-rendered Go and a small client
module that patches the DOM. This package connects that pipeline to Laravel:
pages render inside a Laravel view with `{{head}}`, the client runtime and
generated modules are served as Laravel routes, procedures become Laravel
routes in the web group, and `Load` functions and procedures can read the
Laravel session and user.

Laravel keeps the parts it already owns: routing, middleware, sessions, CSRF,
validation, models, queues, mail, and the HTML shell.

## Install

```sh
go get github.com/metruzanca/laravel-gothic
```

Install the package in `bootstrap/app.go`:

```go
func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{gothic.New()},
	}
}
```

## A page

Write the app in a `.gth` file as usual. The prelude imports gothic for the
model, messages, commands, and procedures:

```go
// app.gth
package main

import (
	"context"

	"github.com/metruzanca/gothic"
)

type Item struct {
	ID   int64
	Text string
}

type Model struct{ Items []Item }

type AddClicked struct{}
type Added struct{ Item Item }

type AddArgs struct {
	Text string `json:"text"`
}

type Procedures interface {
	gothic.RPCService
	Add(ctx context.Context, args AddArgs) (Item, error)
}

func (m Model) Init() gothic.Cmd { return nil }

func (m Model) Update(msg gothic.Msg) (gothic.Model, gothic.Cmd) {
	switch msg := msg.(type) {
	case AddClicked:
		return m, func() gothic.Msg {
			item, err := Add(AddArgs{Text: "from the browser"})
			if err != nil {
				return nil
			}
			return Added{Item: item}
		}
	case Added:
		m.Items = append(m.Items, msg.Item)
	}
	return m, nil
}

view App(model Model) {
	<button onclick={ AddClicked{} }>Add</button>
	<ul>
		for _, item := range model.Items {
			<li key={ item.ID }>{ item.Text }</li>
		}
	</ul>
}
```

Render it from a route in the web group:

```go
route.Get("/{path...}", func(r *web.Request) *web.Response {
	head.Merge(r.Context(), head.Head{Title: "Items"})
	return gothic.Page(r, Model{Items: itemsFor(r.Session().ID())})
})
```

`gothic.Page` renders the app, passes it to the packaged `gothic::app` view,
and returns the response. When a page has typed props, name it with
`PageWithProps` and let a builder turn the props into the model:

```go
return gothic.PageWithProps(r, gothic.PageProps{
	Name:  "posts.show",
	Props: PostProps{Post: post},
}, buildModel)
``` The view calls `{{head}}`, so Laravel's head
metadata, icons, and Vite assets apply.

Override the layout by copying it into your application:

```sh
laravel vendor:publish gothic app
```

or create `resources/views/vendor/gothic/app.html`.

## Procedures

Register the generated procedures on the router:

```go
RegisterProcedures(gothic.NewRegistrar(route), procedures{store})
```

Each procedure becomes `POST /_gothic/rpc/<name>` in the web group, so it gets
the session, CSRF protection, Laravel's error handling, and tracing. The
client sends Laravel's session token in `X-CSRF-TOKEN`.

A procedure takes one typed argument or none. Give the argument a `Rules`
method and Laravel validates it before the procedure runs:

```go
func (f *AddArgs) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Text, rule.Required, rule.Max(200)))
}

func (p procedures) Add(ctx context.Context, args AddArgs) (Item, error) {
	session := gothic.Session(ctx)
	user := gothic.User[models.User](ctx)
	...
}
```

A failed rule returns a `422` with the gothic envelope, and the client receives
`{error: {code, message, fields}}`. Field messages land in `fields`, so a view
can show them next to the input. Return `gothic.Invalid` for errors that are not
field validation.

Procedures read the Laravel request through the context, including the session,
the signed-in user, and any service the application registered. To link to a
named Laravel route, use `gothic.RouteURL`:

```go
href, err := gothic.RouteURL(ctx, "posts.show", "post", &post)
```

### Forms without JavaScript

The same procedure accepts a url-encoded form. With `Rules`, Laravel redirects
back with flashed errors, so a Laravel view can show them next to the input:

```html
<form method="post" action="/_gothic/rpc/Add">
	{{csrfField}}
	<input name="text" value="{{old "text" .}}">
	{{with error "text"}}<p>{{.}}</p>{{end}}
	<button>Add</button>
</form>
```

Fields map to the args struct by JSON name. Fields whose names start with `_`
are reserved for the CSRF token and `_redirect`. On success the registrar
redirects to `_redirect`, else the referer, else `/`.

## Development

`gothic generate` compiles `.gth` files. Add it to the app:

```go
//go:generate go run github.com/metruzanca/gothic/cmd/gothic generate .
```

Run Laravel's serve command as usual. Run `go generate ./...` after changing a
`.gth` file, then restart the server so it picks up the new Go.

## Example

[example/todomvc](example/todomvc) is a TodoMVC app on Laravel Go with
session-scoped lists, two procedures, and a keyed list. Run it with:

```sh
cd example/todomvc
cp .env.example .env
# set APP_KEY to the output of: openssl rand -base64 32
go generate .
go run .
```

## How it fits together

```
app.gth ──gothic generate──> app_gothic.go  (server render, procedure registrar)
                         └─> app_gothic.js  (client update loop)

Laravel route ──> gothic.Page ──> gothic::app view ({{head}}, markup)
                 gothic.NewRegistrar ──> POST /_gothic/rpc/<name>
                 gothic.New ──> GET /_gothic/*  (runtime and modules)
```

gothic owns the app state, the view, and the DOM updates. Laravel owns the
request: session, user, CSRF, errors, routes, and metadata.
