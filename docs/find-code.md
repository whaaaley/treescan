# Find code

[Start here](start.md)

The examples go on from the program in [Start here](start.md#2-find-the-calls).

## Choose what comes back

`roots` and `descend` hold one entry for each kind of code the language knows:

```go
roots[s] = lang.Name(uint16(s)) == "call_expression"
descend[s] = true
```

- `roots` marks the kinds you want.
- `descend` marks the kinds that can hold one. Mark fewer, and treescan skips the rest.

To get the whole tree, pass nil for both:

```go
nodes, ok := p.Scan(source, nil, nil)
```

A grammar names its kinds in its `node-types.json`.

## Step through what was found

This visits each outermost call once:

```go
for at := 0; at < len(nodes); at = int(nodes[at].Next) {
	n := nodes[at]
	fmt.Println(string(source[n.Start:n.End]))
}
```

```
greet(name())
stop()
```

`Next` jumps past everything inside a node. So `name()`, a call inside another, isn't printed.

## Find the ones inside too

Visit every node, and keep the kinds you marked:

```go
for at := range nodes {
	if n := nodes[at]; roots[n.Symbol] {
		fmt.Println(string(source[n.Start:n.End]))
	}
}
```

```
greet(name())
name()
stop()
```

## Look at a node's children

```go
for at := range nodes[0].Kids(nodes, 0) {
	k := nodes[at]
	fmt.Println(lang.Name(k.Symbol), string(source[k.Start:k.End]))
}
```

```
identifier greet
argument_list (name())
```

## Read many files

Load the grammar once. Make one parser for each goroutine, and use it for all of that goroutine's files.

The nodes belong to the parser. The next `Scan` or `Close` overwrites them, so copy what you keep:

```go
kept := slices.Clone(nodes)
```
