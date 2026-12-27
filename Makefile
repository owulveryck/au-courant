.PHONY: demo demo-auto test

# Alice and Bob, live: two Claude Code sessions in tmux, in a temporary folder.
# DEMO_LANG=fr for French.
demo:
	@go run ./demo

# The same without the interface of Claude Code: nothing to accept, and the
# hooks are shown in the conversations.
demo-auto:
	@DEMO_AUTO=1 go run ./demo

test:
	go vet ./...
	go test ./...
