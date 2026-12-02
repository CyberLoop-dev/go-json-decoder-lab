<p align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=0:111827,100:0F766E&height=170&section=header&text=Go%20JSON%20Decoder%20Lab&fontSize=34&fontColor=F8FAFC&animation=fadeIn" width="100%" alt="Animated project header">
</p>
<p align="center">
  <img src="https://readme-typing-svg.demolab.com?font=Fira+Code&size=21&duration=2600&pause=700&color=2DD4BF&center=true&vCenter=true&width=760&lines=Decode%20JSON%20deliberately%2C%20not%20accidentally" alt="Animated project tagline">
</p>
<p align="center">
  <img src="https://img.shields.io/github/license/CyberLoop-dev/go-json-decoder-lab?style=for-the-badge" alt="MIT license">
  <img src="https://img.shields.io/github/languages/top/CyberLoop-dev/go-json-decoder-lab?style=for-the-badge" alt="Top language">
  <img src="https://img.shields.io/github/stars/CyberLoop-dev/go-json-decoder-lab?style=for-the-badge" alt="GitHub stars">
  <img src="https://img.shields.io/github/last-commit/CyberLoop-dev/go-json-decoder-lab?style=for-the-badge" alt="Last commit">
</p>
<p align="center"><img src="assets/mark.svg" width="190" alt="Go JSON Decoder Lab project mark"></p>

## 🧭 Overview

A runnable Go lab for common `encoding/json` decoder decisions. It compares normal decoding with strict unknown-field rejection, checks for extra top-level JSON values, and shows how `UseNumber` preserves numeric text when decoding into interface values.

## ✨ Features

- 🧱 Reject unknown object fields with `DisallowUnknownFields`.
- 🚦 Detect a second top-level JSON value instead of silently ignoring it.
- 🔢 Use `UseNumber` to avoid converting every generic number to `float64`.
- 🧪 Compare successful and intentionally invalid sample payloads.

## 🖥️ Demo

No hosted demo is published. Run the local examples with the commands below; the tools use only local sample inputs.

## 🚀 Quick Start

```bash
go run .
```
Requires Go 1.21 or newer.

## 🧰 Tech Stack

- **Go 1.21+** — `encoding/json`, `bytes`, and the standard library
- **No external dependencies**

## 📁 Folder Structure

```text
go.mod
main.go
assets/mark.svg
README.md
LICENSE
.gitignore
```

## 🗺️ Roadmap

- 🧪 Add examples for custom `UnmarshalJSON` methods.
- 📦 Add a small stdin mode for local JSON files.
- 📚 Explain duplicate object keys and decoder behavior.

## 🤝 Contributing

- 🧩 Open an issue with a clear use case or reproducible example.
- 🔧 Keep pull requests focused and document any behavior changes.
- 📝 Prefer small examples that are easy for beginners to run.

## 📄 License

MIT License. See [LICENSE](LICENSE).

<p align="center"><img src="https://capsule-render.vercel.app/api?type=waving&color=0:0F766E,100:111827&height=100&section=footer&animation=fadeIn" width="100%" alt="Animated wave footer"></p>
