{{/* for i := 0; i < 3; i++ { */}}
<li>item</li>
{{/* } */}}{{/* 
var list = []string{"Uno", "Dos", "Tres",
        "Cuatro", "Cinco", "Seis"} */}}{{ range $item := list }}
<li>{{ $item }}</li>
{{ end }}
<p>{{ "This code is 
    <escaped>!" }}
    </p>
    <p>{{ "This code is 
        <escaped>!" }}
        </p>
        <p>{{ "This code is <strong>not</strong> escaped!" }}
        </p>
        <p>{{ "This code is <strong>not</strong> escaped!" }}
        </p>
