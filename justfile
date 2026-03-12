set positional-arguments

test *args:
	go test ./... {{args}}
