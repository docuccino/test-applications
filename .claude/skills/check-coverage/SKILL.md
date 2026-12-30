---
name: check-coverage
description: Compare what a framework offers, in its docs, source and changelog at the locked version, with what its application shows, and write the result in coverage.json. Use when a framework was updated, when `make check` or a Dependabot pull request says that nobody looked at a version, or when somebody asks whether everything is covered or what is missing. It finds and records gaps; add-feature closes them.
---

# Check the coverage of a framework

Three files of each application, `go/laravel` here:

- `surface.json`: every page of the docs and every package, at the version in use. `make record` writes it.
- `coverage.json`: a row for each of them, and under `looked` the version and date of the last look. You write it.
- `features.json`, at the root: the features that the rows name.

`make check` fails when a page or package has no row, a row names what is gone, or `looked` has another version. It
cannot know whether a row is true. That is your work.

## 1. What is new

```sh
make -C go/laravel news      # before you change "looked"
make record && git diff --stat && git diff go/laravel/surface.json
```

Nothing new, and nobody asked for a full look: stop here. After an update, look at the pages and packages that the
changelog names, and at the new ones. For a full look, or a first one, take all.

The diff of `evidence.json` shows which answers the new version changed. Each is a feature too, or a mistake of theirs.

## 2. Read each page and package

The docs and source are on disk at the locked version:

```sh
(cd go/laravel && go list -m -f '{{.Dir}}' go.laravel.com)   # its docs/ has the pages
make -C go/laravel unused PARTS="auth middleware validation/rule"
```

Go through the headings of a page, not its title. Every gap of the first look was a section on a page that seemed
covered. `unused` finds them faster: it prints each exported name that the application never uses. It goes by name, so
a method that shares its name with another can be hidden. Most of the list does not matter: ask of each name whether a
client could see a difference in the path, the request, the status, a header or the body.

| What you find | Row |
|---|---|
| A recorded route shows it | its `features`. Check in `evidence.json` that an answer really shows it. |
| It can touch a request or an answer, and no route shows it | a sentence in `missing`, as in `features.json`, next to the `features` that are shown |
| No client can see it | `none` with the reason, or a feature that has `"affects_api": false` |
| A client can see it, but it does not belong here | a feature with `none`, such as `inertia`, and that feature in the row |

One row can have several pages and packages when the same features show them. Undocumented things in the source count
too: a client sees them all the same.

## 3. Write it down

Rows go in `coverage.json`, then the version and today's date in `looked`. Change `looked` last, and only for a package
whose news you read. Then:

```sh
make check
make missing APP=go/laravel     # the list for add-feature
```

A shared thing that is missing in one application is missing in all. Mark it once, in the application whose framework
you looked at.

## Done

`make check` passes, `news` says that there is nothing new, and everything that a client can see and no route shows is in
`make missing`. Report what you added to `missing`, and which pages you read only by their headings.
