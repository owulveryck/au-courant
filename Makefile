.PHONY: demo demo-team demo-mixed demo-mixte demo-full demo-auto test

# Alice and Bob, live: two Claude Code sessions in tmux, in a temporary folder.
# DEMO_LANG=fr for French.
demo:
	@go run ./demo

# Alice in Claude Code, Bob in GitHub Copilot CLI, on the same space.
demo-mixed demo-mixte:
	@DEMO_BOB=copilot go run ./demo

# The same with a longer scene, which explains au-courant: Alice and Bob prepare
# this very demo. Decisions go both ways, and one replaces another.
# In bold, what each agent says it owes to the other session.
demo-full:
	@DEMO_FULL=1 DEMO_BOB=copilot go run ./demo

# Three agents write code at the same time, on three branches: Alice changes what
# Bob and Carol rely on. Nothing to accept. At the end, the branches are merged.
demo-team:
	@DEMO_TEAM=1 go run ./demo

# The same as demo without the interface of Claude Code: nothing to accept, and the
# hooks are shown in the conversations.
demo-auto:
	@DEMO_AUTO=1 go run ./demo

test:
	go vet ./...
	go test ./...
