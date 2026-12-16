# Contributing

Changes to the code and reports of your own experience are both welcome.

## Share an experience

Did you try another model, another database or other questions? Add it to the table in [Lessons learned](docs/lessons-learned.md#team-experiences), including when it did **not** work. Please note:

- your computer and its memory
- the models you used
- how many test questions were correct, out of how many
- what surprised you

## Change the code

1. Create a branch: `git switch -c short-description`
2. Make the change. The [developer guide](docs/developer-guide.md) shows where things are.
3. Run the checks: `go vet ./... && go test ./...`
4. Run the workflow once from start to end.
5. Update the documentation if the behaviour changed.
6. Open a pull request. Say what you changed, why, and how you tested it.

## Never commit

- **`.env`**, which holds passwords. Git ignores it already.
- **Real customer or company data**, including in screenshots, test questions and SQL.
- **API keys.**

If a secret is pushed by mistake, change it immediately. Deleting the file is not enough, because it stays in the Git history.
