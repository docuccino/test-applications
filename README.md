# Test applications

One large, realistic application per framework. Each one is the API of the same helpdesk: tickets, customers,
invoices, devices, courses and bookings.

They are here for three things:

- to show what [Docuccino](https://github.com/docuccino), a generator of OpenAPI documents, has to understand;
- to test Docuccino, and any other tool that reads an application, against what the application really answers;
- to prove that a port to another language answers the same.

| Application | Framework | What it shows |
|---|---|---|
| [go/laravel](go/laravel) | Laravel for Go | [FEATURES.md](go/laravel/FEATURES.md) |

Applications for other languages and frameworks come next to it, in `<language>/<framework>`.

## Run it

You need the language of the application, and `make`. For `go/laravel` that is Go 1.27. No database, queue or other
service has to run.

```sh
make run      # serves go/laravel at http://localhost:8000, with a filled database
make test     # runs the tests of every application
make record   # writes what every application answers now
make check    # checks all of it, as CI does
```

The first run downloads and builds the dependencies, which takes a minute or two. After that, each takes less than half
a minute.

## Shared routes and framework routes

Any framework can have most of the routes. Those are **shared**: every application has them, with the same paths,
fields, statuses and errors. The others show what one framework has, or does its own way. They are the
**framework's**, mostly under `/api/framework`.

[features.json](features.json) says which is which. It also has every feature, and for each application the routes that
show it, or the reason that none does. `make check` fails when a route is in neither list or was never recorded, when a
feature names a route that is not there, and when two applications answer the same shared request in a different way.

## Test your own tool

Each application has two files that you can use without running it:

- `routes.json`: every route. `methods` is empty when a route answers all of them. The other keys are the framework's.
- `evidence.json`: requests that were really sent, and the answers that really came back.

An entry of `evidence.json`:

| Key | What it holds |
|---|---|
| `Case` | What the request tries. With `Method` and `Path` it is the name of the request in every application. |
| `Method`, `Path` | The route, with its parameters as the framework writes them. |
| `Query` | The query, as lists of values, or null. |
| `RequestHeaders`, `RequestBody` | What was sent. For an upload, the fields and the name and size of each file. |
| `Status`, `Type`, `Headers`, `Body` | What came back. `Body` is JSON when it can be read as JSON, or else text. |

To test a tool that makes an OpenAPI document:

1. Let it read the source of the application. Do not give it `evidence.json`.
2. For each entry, find the operation for `Method` and `Path` in the document.
3. Check that the document has the `Status` with the media type of `Type`, and that `Body` fits its schema.
4. For an entry that succeeded, check that the query, headers and body of the request fit too.

A document can also say too much. We send each route a request for every status that we know it can give, so a
documented status that `evidence.json` does not have is worth a look.

## Add a feature

The application and its recording come first, then `features.json`. [CONTRIBUTING.md](CONTRIBUTING.md) has the steps.

## Security

These applications are written with the care of a product, but a few weaknesses are there on purpose.
[SECURITY.md](SECURITY.md) lists each, and says how to report another. Do not put an application online as it is.

## License

[MIT](LICENSE)
