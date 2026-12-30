# Test applications

One large application per framework, in `<language>/<framework>`. All of them are the API of the same helpdesk. They
test Docuccino, a generator of OpenAPI documents, and anybody else's tool, against what an application really answers.

`README.md` explains the files, `CONTRIBUTING.md` how to change them and what is easy to forget. Read both before the
first change.

## Rules

- **The application comes first.** Write it as a good developer of its framework would, and record what it answers.
  Never change it to suit a tool, Docuccino included, and never write down an answer that was not recorded.
- **Shared or the framework's.** What any framework can do is shared: every application has it, with the same paths,
  fields, statuses and errors. The rest goes under `/api/framework`.
- **Every application, or a reason.** A feature is done when each application shows it or says why not: `none` for a
  feature, `differs` for an answer. "Not written yet" is no reason.
- **`go/laravel` is the reference.** When another application shows that it is wrong, change the reference.
- **No weakness without `Deliberate:`** in a comment, and a line in `SECURITY.md`.
- **Nothing private.** Invented people and companies, `example.com`, no paths of your computer, no real keys.
- **Plain, short English.** A comment says why.

## Commands

| Command | What it does |
|---|---|
| `make check` | The tests, the recording and `features.json`. Run it before you say that something is done. CI also records again, compares, and looks for known vulnerabilities. |
| `make record` | Writes what every application answers now. Read the diff of `evidence.json` after it. |
| `make features` | Writes each `FEATURES.md` from `features.json`. |
| `make missing APP=go/laravel` | What an application lacks. For any but the reference, `RUN="tickets"` says what is wrong in that run. |
| `make -C go/laravel news` | What changed in the framework since somebody last compared it. |
| `make -C go/laravel unused PARTS="web auth"` | What the framework offers and the application does not use. |
| `make run APP=go/laravel` | Serves it at http://localhost:8000, with a filled database. |

`FEATURES.md`, `routes.json`, `evidence.json`, `surface.json` and `helpdesk.json` are made by these commands. Do not edit
them. `features.json` and `coverage.json` are written by hand.

## Skills and agents

- `add-feature`: one feature, in every application.
- `add-language`: a new application, from nothing.
- `check-coverage`: what a framework has and its application does not show.
- `application-reviewer` and `security-reviewer`: agents that read and attack, and change nothing.
