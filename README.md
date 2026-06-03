## CLI-DEMO

Add this dependency

```bash
go get -u github.com/spf13/cobra@latest
```

Build and Run the App

```bash
go build -o taskcli
```

---

View Automated Help Menu:

```bash
./taskcli --help
```

Run Subcommand:

```bash
./taskcli add "Write Documentation"
# Output: Successfully added task: 'Write Documentation' with [low] priority!
```

Run Subcommand with Flags:

```bash
./taskcli add "Fix Core Bugs" -p high
# Output: Successfully added task: 'Fix Core Bugs' with [high] priority!
```
