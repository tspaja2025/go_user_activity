# Go Github User Activity CLI

A simple command-line Github user activity built with Go.

## Roadmap.sh beginner project
This project was created as a part of github user activity beginner project.
Check out the project details [roadmap.sh](https://roadmap.sh/projects/github-user-activity)

---

## Installation

Clone the repository:

```bash
git clone https://github.com/tspaja2025/go_user_activity.git
cd go_user_activity
```

Run the application:

```bash
go run main.go <username>
```

---

## Usage

### Get events

```bash
go run main.go <username>
```

---

## Example Output

```text
[2026-05-12T17:37:33Z] torvalds -> torvalds/linux (PushEvent)
[2026-05-12T17:17:40Z] torvalds -> torvalds/linux (PushEvent)
```

---

## Technologies Used

* Go
* Standard library packages:

  * `encoding/json`
  * `fmt`
  * `io`
  * `net/http`
  * `os`

## Learning Goals

This project was built to practice:

* Github API
* JSON encoding/decoding
* HTTP response/request

---

## License

This project is open source and available under the MIT License.
