package pretty_test

import (
	"os"
	"path"
	"testing"

	"github.com/jordanbrauer/jade"
	"github.com/jordanbrauer/jade/example/v1.0/internal/pretty"
)

func compileExample(t *testing.T, dir, name string) string {
	t.Helper()
	source, err := os.ReadFile(path.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := jade.New(os.DirFS(dir)).Compile(name, source)
	if err != nil {
		t.Fatal(err)
	}
	return compiled
}

func TestPrPrintExamples(t *testing.T) {
	examples := []struct {
		name string
		dir  string
		file string
		want string
	}{
		{
			name: "v1.0",
			dir:  "../..",
			file: "template.jade",
			want: `<!DOCTYPE html>
<html lang="en">
    <head>
        <title>{{ .pageTitle }}</title>
        <script type="text/javascript">
            if (foo) {
                bar(1 + 5)
            }
        </script>
    </head>
    <body>
        <h1>Jade - node template engine</h1>
        <div id="container" class="col">{{ if .youAreUsingJade }}
            <p>You are amazing</p>
            {{ else }}
            <p>Get on it!</p>
            {{ end }}
            <p>Jade is 
                <a terse="terse"></a>
                and simple
                templating language with a <strong>focus</strong> on performance
                and powerful features.
            </p>
        </div>
    </body>
</html>
`,
		},
		{
			name: "actions",
			dir:  "../../actions",
			file: "template.jade",
			want: `<!DOCTYPE html>
<html lang="en">
    <head>
        <meta charset="utf-8"/>
        <title>Title</title>
    </head>
    <body>
        <p>ads</p>
        <ul>
            <li>The name is {{.Name}}.</li>
            <li>The age is {{.Age}}.</li>
        </ul>
        {{ range $_ := .Emails }}
        <div>An email is {{.}}</div>
        {{ end }}{{ with .Jobs }}{{ range $_ := $.Jobs }}
        <div>
            An employer is {{.Employer}}
            and the role is {{.Role}}
        </div>
        {{ end }}{{ end }}
    </body>
</html>
`,
		},
		{
			name: "jade_include",
			dir:  "../../jade_include",
			file: "template.jade",
			want: `<!DOCTYPE html>
<html>
    <head>
        <title>My Site</title>
        <script src="/javascripts/jquery.js"></script>
        <script src="/javascripts/app.js"></script>
    </head>
    <body>
        <h1>My Site</h1>
        <p>{{ bold "Welcome to my super lame site."}}</p>
        <div id="footer">
            <p>Copyright (c) foobar</p>
        </div>
    </body>
</html>
`,
		},
		{
			name: "jade_extends",
			dir:  "../../jade_extends",
			file: "index.jade",
			want: `<!DOCTYPE html>
<html>
    <head>
        <title>Article Title</title>
    </head>
    <body>
        <h1>My Article</h1>
    </body>
</html>
`,
		},
	}

	for _, tc := range examples {
		t.Run(tc.name, func(t *testing.T) {
			got := pretty.PrPrint(compileExample(t, tc.dir, tc.file))
			if got != tc.want {
				t.Errorf("PrPrint output mismatch:\ngot:\n%q\nwant:\n%q", got, tc.want)
			}
		})
	}
}
