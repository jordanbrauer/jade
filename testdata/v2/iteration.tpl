<ul>{{ range $val := []int{1, 2, 3, 4, 5} }}
    <li>{{ $val }}</li>
    {{ end }}
</ul>
<ul>{{ range $index, $val := []string{"zero", "one", "two"} }}
    <li>{{ strconv.Itoa($index) + ": " + $val }}</li>
    {{ end }}
</ul>
<ul>{{ range $index, $val := map[int]string{1:"one",2:"two",3:"three"} }}
    <li>{{ strconv.Itoa($index) + ": " + $val }}</li>
    {{ end }}
</ul>
{{/*  
 qfs := func (condition bool, iftrue, iffalse []string) []string {
       if condition {
           return iftrue
       } else {
           return iffalse
       }
   }
 var values = []string{}
*/}}
<ul>{{ range $val := qfs(len(values)>0, values, []string{"There are no values"}) }}
    <li>{{ $val }}</li>
    {{ end }}
</ul>
{{/* var values1 = []string{} */}}
<ul>{{ range $val := values1 }}
    <li>{{ $val }}</li>
    {{ else }}
    <li>There are no values1</li>
    {{ end }}
</ul>
{{/* var n = 0; */}}
<ul>{{ range n < 4 }}
    <li>{{ n ; n++ }}</li>
    {{ end }}
</ul>
