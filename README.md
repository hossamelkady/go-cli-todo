# Go CLI Todo

A small to-do list for the terminal, written in Go with only the standard library.
Add, list, complete and delete tasks. The list is saved in a JSON file, so it is still there next time.

Watch the video on the Solve & Ship YouTube channel: https://www.youtube.com/@solveandship

## Build it

You need Go 1.27 or newer.

```bash
go build -o todo .
```

On Windows, build `todo.exe` with `go build -o todo.exe .` and run it as `.\todo.exe`.

## Use it

```bash
./todo add Buy milk
./todo add "Record the Go video"
./todo list
./todo done 1
./todo delete 2
```

```
[x] 1  Buy milk
[ ] 3  Record the Go video
1 of 2 done
```

Tasks are saved in `todos.json` in the folder you run the command from.
To keep one list for the whole computer, point `TODO_FILE` at a file:

```bash
export TODO_FILE="$HOME/todos.json"
```

## Tests

```bash
go test -v ./...
```

## Where the code is

- `main.go`: reads the command, calls the todo package, prints the result
- `internal/todo/todo.go`: the `Item` and `List` types, and saving to JSON
- `internal/todo/todo_test.go` and `main_test.go`: the tests
