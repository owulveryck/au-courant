# au-courant

**English** · [Français](README.fr.md)

**Alice decides. Bob's agent knows. Nobody had to tell it.**

Your AI agents each work in their own bubble. What one session decides, the others find out at the PR, once the work is done. `au-courant` carries decisions from one session to the others while they can still use them, for code or any other working conversation.

![Animation. Alice talks about authentication; the classifier picks this subject from a closed list and code records it in the tuple space. Bob talks about the same subject, and Bob's agent writes a welcome message that asks for a password. Alice decides: GitHub account, no password. The classifier answers "impact: yes", Alice's agent fills in a form whose subject comes from the same list, and code publishes the decision. At Bob's next message, a hook passes it to Bob's agent, which corrects the welcome message.](docs/assets/conversation.en.svg)

*A made-up scene: authentication does not exist in au-courant yet. To see real agents pass decisions on, in another scene: [video of Claude Code and GitHub Copilot side by side](docs/assets/demo-claude-copilot.en.webm) (2 min 10, no sound).*

- **Nothing to remember.** Hooks do the listening and the telling, at every message and every action.
- **No noise.** A session only hears about the subjects it is working on.
- **No free-for-all.** The model never writes to the shared space: it picks from a closed list or fills in a form, and code does the rest.

> **Prototype.** The space provided is a local file: it links the sessions of a single machine. Messages shown to the agent are in French.

## Does it work?

Bob is planning a release for 12 January. In another session, Alice moves it to 16 March. Bob then asks for the details of the last week.

| | Bob's agent plans for |
|---|---|
| Without au-courant (1 run) | 12 January |
| **With au-courant (3 runs out of 3)** | **16 March, explaining why** |

Encouraging, not conclusive: few runs, on a case built for the occasion. [Read the trials](docs/en/explanation/first-trial.md), including what they do not show.

## Try it

**See it live.** Two real Claude Code sessions side by side in tmux, with the classifier and the shared space below:

```sh
git clone https://github.com/owulveryck/au-courant && cd au-courant
make demo
```

It takes about a minute, and needs Go, tmux, and Claude Code signed in: the calls count towards your usage. Claude Code first asks whether to trust the temporary folder: choose *Yes* in Alice's pane. The demo then types what Alice and Bob say; what the agents answer is not written in advance. Afterwards, carry on with either of them yourself.

`Ctrl-q` quits and erases the folder. Claude Code keeps its usual history of both sessions, and remembers that the folder was trusted. `make demo-auto` does the same without the interface: nothing to accept, and every hook shown.

**Two agents of different makes.** `make demo-mixed` puts Alice in Claude Code and Bob in [GitHub Copilot CLI](https://docs.github.com/en/copilot/concepts/agents/about-copilot-cli), on the same space. Each asks whether to trust the folder; Bob's calls count towards your Copilot plan.

**The demo that explains itself.** `make demo-full` plays a longer scene with the same two agents. Alice, an engineer, and Bob, a product manager, prepare the very demo you are watching, and say what to look at in the pane below: a question that publishes nothing, a decision that corrects the other's work, another that replaces it. The agents put in bold what they write because of the other session. They judge that themselves, so take it as a pointer, not as proof: the pane below shows what was really published.

[![Recording of the demo. On the left, Alice decides in Claude Code that the au-courant demo will be live, in 3 minutes, without slides. On the right, Bob asks GitHub Copilot CLI whether the invitation is still right: the agent corrects it, with what comes from Alice in bold. Alice then changes the length to 5 minutes, and the final invitation follows. Below, the classifier and the tuple space, where the replaced decision is greyed out.](docs/assets/demo-claude-copilot.en.webp)](docs/assets/demo-claude-copilot.en.webm)

*2 min 10, no sound. Click for the full video.*

**Install it:**

```sh
go install .
```

- [**Getting started**](docs/en/tutorial/getting-started.md): play both sessions yourself in a terminal, without starting any agent.
- [**Install in a repository**](docs/en/how-to/install-in-a-repository.md): three small files, then talk to Claude Code as usual.

## How it works

Sessions do not message each other. They publish *tuples* in a shared space, and each finds there what concerns it. The idea comes from [Linda](https://blog.owulveryck.info/2017/02/03/linda-31yo-with-5-starving-philosophers....html), a coordination language from the 1980s.

| Step | Who | Deterministic? |
|---|---|---|
| Act at the right moment | A **hook** | Yes |
| Recognise the subject, spot a decision | The **classifier**, from a closed list | Depends on the classifier; always measurable |
| Write the announcement in one sentence | The **agent**, through a form | No |
| Check, sign, date and publish it | The **core** | Yes |
| Find whom to tell: same subject, exactly | The **space** and the core | Yes |
| Draw the consequences | The **agent** on the other side | No |

**The classifier is a role, not a technique.** It can be a small "System 1" model, which reacts without reasoning, or a deterministic computation: keywords, cosine similarity. Claude Haiku is provided; on 56 invented exchanges, it found at least 48 subjects out of 51 and all 25 announcements, with no false alert, in two runs. Any program can replace it: [which one to choose](docs/en/how-to/plug-in-an-adapter.md#which-one-to-choose).

**For code, you can do without it.** A subject may have paths: the file being edited is enough to recognise it, and the first edit is held back until the agent has said what it is going to do.

## Make it yours

![Hexagonal architecture. In the centre, the core holds the rules. On the left, what calls it: Claude Code hooks, MCP form, au-courant command. On the right, four ports and their adapters: the space, the classifier, the subject source and the session memory.](docs/assets/architecture.en.svg)

The core knows nothing of Claude Code, Git or files. Your tickets can provide the subjects, your program can be the classifier, and your backend can link a whole team: [plug in an adapter](docs/en/how-to/plug-in-an-adapter.md).

## How does it compare to AI-DLC?

[Collaborative AI-DLC](https://github.com/aws-samples/sample-collaborative-ai-dlc), an open source sample from AWS, starts from the same observation: what one session decides is lost to the others. The answer is different.

| | Collaborative AI-DLC | au-courant |
|---|---|---|
| What it is | A platform to deploy in your AWS account | A command and hooks |
| Where agents work | In the cloud, started by an orchestrator | In everyone's usual session |
| Method | AI-DLC, from requirements to PR, with human approvals | None imposed |
| What passes from one piece of work to another | Team knowledge, supplied when a stage starts | Decisions, passed on at the next message or action |
| Scope today | A team | A single machine |

**Choose AI-DLC** to have a team and its agents work in a shared framework, with approvals, traceability and cost tracking. **Choose au-courant** to keep independent sessions informed while they work, without changing tools.

*Based on the AI-DLC documentation and code in December 2026, without deploying it.*

## Documentation

- **Learn**: [Getting started](docs/en/tutorial/getting-started.md)
- **Do**: [Install in a repository](docs/en/how-to/install-in-a-repository.md) · [Plug in an adapter](docs/en/how-to/plug-in-an-adapter.md)
- **Look up**: [Tuples, tools, hooks and configuration](docs/en/reference/reference.md)
- **Understand**: [Determinism and semantics](docs/en/explanation/determinism-and-semantics.md) · [The first trials](docs/en/explanation/first-trial.md)

## Licence

[MIT](LICENSE)
