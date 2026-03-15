# phish

A CLI tool for detecting phishing URLs powered by a trained ML model. Built in Go, backed by [URL_CHECKER](https://github.com/mannansainicyber/URL_CHECKER) — a Flask + scikit-learn phishing detection API.

```bash
phish check https://suspicious-login-paypal.com
# [!] PHISHING  91% confidence  (model)

phish check https://google.com
# [✓] SAFE      97% confidence  (model)
```

---

## How it works

```
phish check <url>  →  POST /predict  →  Flask + ML Model  →  result
```

The CLI sends the URL to a local Flask API which runs it through a trained Random Forest/SVM model and returns a verdict with confidence score.

---

## Requirements

- Go 1.21+
- Python 3.x
- The [URL_CHECKER](https://github.com/mannansainicyber/URL_CHECKER) Flask server running locally

---

## Install

```bash
git clone --recurse-submodules https://github.com/mannansainicyber/phish
cd phish
go build -o phish
sudo mv phish /usr/local/bin/
```

> `--recurse-submodules` automatically clones the URL_CHECKER Flask server too.

---

## Usage

### 1. Start the Flask server

```bash
cd URL_CHECKER
pip install -r requirements.txt
python app.py
```

Server runs at `http://localhost:5000`.

### 2. Run the CLI

```bash
phish check <url>
```

Examples:

```bash
phish check https://google.com
# [✓] SAFE      97% confidence  (model)

phish check https://paypal-login-secure.suspicious.com
# [!] PHISHING  91% confidence  (model)

phish check https://192.168.1.1/admin
# [!] PHISHING  78% confidence  (model)
```

---

## Output

| Output | Meaning |
|---|---|
| `[✓] SAFE` | URL is likely safe |
| `[!] PHISHING` | URL is likely phishing |
| `(model)` | Result from ML model |
| `(cache)` | Result from local cache |

---

## Project structure

```
phish/
├── main.go
├── cmd/
│   ├── root.go
│   └── check.go
├── URL_CHECKER/        ← Flask API (submodule)
│   ├── app.py
│   ├── model.pkl
│   ├── features.py
│   └── utils/
├── go.mod
└── README.md
```

---

## Built with

- [Cobra](https://github.com/spf13/cobra) — CLI framework
- [URL_CHECKER](https://github.com/mannansainicyber/URL_CHECKER) — Flask + scikit-learn phishing detection API

---

## Related

- [log-ag](https://github.com/mannansainicyber/log-aggregator) — CLI log aggregator also built in Go

---

## License

MIT