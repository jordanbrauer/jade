<ul id="users">{{ range $name, $user := users }}
    <li class="{{ print "user-" + $name }}">{{ $name }} {{ $user.email }}</li>
    {{ end }}
</ul>
