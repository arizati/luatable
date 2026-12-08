package luatable_test

import (
	"errors"
	"fmt"

	luatable "github.com/arizati/luatable"
)

func ExampleParse() {
	value, err := luatable.Parse(`{ name = "demo", items = { 1, 2, 3 } }`)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	table := value.(map[string]any)
	fmt.Println(table["name"])
	fmt.Println(table["items"])

	// Output:
	// demo
	// [1 2 3]
}

func ExampleParse_array() {
	value, err := luatable.Parse(`{ "a", "b", "c" }`)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(value.([]any))

	// Output:
	// [a b c]
}

func ExampleParseTable() {
	table, err := luatable.ParseTable(`{ 1, 2, kind = "demo" }`)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	for _, entry := range table.Entries() {
		fmt.Printf("%v=%v\n", entry.Key, entry.Value)
	}

	// Output:
	// 1=1
	// 2=2
	// kind=demo
}

func ExampleTable_Entries() {
	table, err := luatable.ParseTable(`{
		name = "demo",
		port = 8080.0,
		tags = { "a", "b" },
	}`)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	for _, entry := range table.Entries() {
		// port is written as a float and converts to an int64, as
		// math.tointeger does; name is a string and does not convert.
		if port, ok := entry.As[int64](); ok {
			fmt.Println(entry.Key, port)
		}

		// Read a nested array without building an intermediate []any.
		if tags, ok := entry.AsSlice[string](); ok {
			fmt.Println(entry.Key, tags)
		}
	}

	// Output:
	// port 8080
	// tags [a b]
}

func ExampleParseModule() {
	table, err := luatable.ParseModule("return {\n\tdebug = true,\n}")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	debug, _ := table.Get("debug")
	fmt.Println(debug)

	// Output:
	// true
}

func ExampleParser() {
	var p luatable.Parser

	value, err := p.Parse(`{ 1, [true] = "yes" }`)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(value)

	// Output:
	// map[1:1 true:yes]
}

func ExampleSyntaxError() {
	_, err := luatable.Parse("{ a = }")

	var syntaxErr *luatable.SyntaxError
	if errors.As(err, &syntaxErr) {
		fmt.Printf("line %d, column %d: %s\n", syntaxErr.Line, syntaxErr.Column, syntaxErr.Msg)
	}

	// Output:
	// line 1, column 7: unexpected '}', expected a value
}

func ExampleGetAs() {
	src := `{ name = "demo", ports = { 8080, 9090 } }`

	name, ok, err := luatable.GetAs[string](src, "name")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(name, ok)

	// Positional keys start at 1, as they do in Lua.
	first, ok, _ := luatable.GetAs[int64](src, "ports", 1)
	fmt.Println(first, ok)

	ports, ok, _ := luatable.GetSlice[int64](src, "ports")
	fmt.Println(ports, ok)

	// Output:
	// demo true
	// 8080 true
	// [8080 9090] true
}

func ExampleAs() {
	table, err := luatable.ParseTable(`{ name = "demo", port = 8080 }`)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	// The two results of a lookup are the two arguments of As.
	port, ok := luatable.As[int64](table.Get("port"))
	fmt.Println(port, ok)

	name, ok := luatable.As[string](table.Get("name"))
	fmt.Println(name, ok)

	// A missing field fails the conversion.
	size, ok := luatable.As[int64](table.Get("size"))
	fmt.Println(size, ok)

	// Output:
	// 8080 true
	// demo true
	// 0 false
}

func ExampleAsSlice() {
	value, err := luatable.Parse(`{ ports = { 8080, 9090 } }`)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	// The generic representation hands an array out as a []any, and the type
	// assertion reports whether it is there, which is the flag AsSlice takes.
	table := value.(map[string]any)
	raw, ok := table["ports"].([]any)
	ports, ok := luatable.AsSlice[int64](raw, ok)
	fmt.Println(ports, ok)

	// Output:
	// [8080 9090] true
}

func ExampleParser_lenient() {
	var p luatable.Parser
	p.Lenient = true

	table, err := p.ParseTable(`{ id = 1, fn = loadstring("\27LJ") }`)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	id, _ := table.Get("id")
	fmt.Println(id)

	fn, _ := table.Get("fn")
	fmt.Println(fn.(luatable.Skipped).Text)

	// Output:
	// 1
	// loadstring("\27LJ")
}

func ExampleTable_GetAs() {
	table := luatable.MustParseTable(`{server = {port = 8080.0, tags = {"web", "api"}}}`)
	port, ok := table.GetAs[int64]("server", "port")
	fmt.Println(port, ok)
	tags, ok := table.GetSlice[string]("server", "tags")
	fmt.Println(tags, ok)
	// Output:
	// 8080 true
	// [web api] true
}
