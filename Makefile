.PHONY: demo test

# Two live Claude Code sessions in tmux, in a temporary folder. DEMO_LANG=fr for French.
demo:
	go run ./demo

test:
	go vet ./...
	go test ./...
