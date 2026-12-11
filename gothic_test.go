package gothic

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type testModel struct{ Text string }

func (m testModel) Init() Cmd { return nil }

func (m testModel) Update(Msg) (Model, Cmd) { return m, nil }

func (m testModel) View() Component {
	return ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<div data-gothic-root="app">`+m.Text+`</div>`)
		return err
	})
}

func TestPageRendersMarkupInThePackageLayout(t *testing.T) {
	options := laravel.Options{
		Packages: []laravel.Package{New()},
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/", func(r *web.Request) *web.Response {
				head.Merge(r.Context(), head.Head{Title: "Todo"})
				return Page(r, testModel{Text: "hello"})
			})
		}},
	}
	client := laraveltest.New(t, options)
	res := client.Get("/").AssertOK()
	for _, want := range []string{
		"hello",
		`data-gothic-root="app"`,
		"window.__gothic",
		`"csrfHeader":"X-CSRF-TOKEN"`,
		"<title>Todo",
	} {
		res.AssertSee(want)
	}
}

func TestPackageServesAssets(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{New()}})
	res := client.Get(FrameworkPrefix + "/runtime.js").AssertOK()
	if !strings.Contains(res.Body, "export") {
		t.Fatalf("runtime body does not look like a module:\n%s", res.Body)
	}
	client.Get(FrameworkPrefix + "/missing.js").AssertNotFound()
}

func TestFailWritesTheGothicEnvelope(t *testing.T) {
	res := Fail(&Error{
		Status:  http.StatusUnprocessableEntity,
		Code:    "invalid_argument",
		Message: "write something first",
		Fields:  map[string]string{"text": "required"},
	})
	if res.Status != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", res.Status)
	}
	body := renderResponse(t, res)
	for _, want := range []string{
		`"code":"invalid_argument"`,
		`"message":"write something first"`,
		`"text":"required"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("envelope missing %q: %s", want, body)
		}
	}
}

func TestFailHidesPlainErrors(t *testing.T) {
	body := renderResponse(t, Fail(errors.New("database password is hunter2")))
	if strings.Contains(body, "hunter2") {
		t.Errorf("plain error leaked to the client: %s", body)
	}
	if !strings.Contains(body, `"message":"internal server error"`) {
		t.Errorf("missing internal message: %s", body)
	}
}

func renderResponse(t *testing.T, res *web.Response) string {
	t.Helper()
	return string(res.Body)
}
