# Contributing Guidelines

Thank you for considering contributing to **Explain It to Me – AI Text Simplifier**!
We welcome all improvements—bug fixes, new features, UI enhancements, documentation updates, and ideas.

---

## How to Contribute

### 1. **Fork the Repository**

Click the **Fork** button at the top right of the GitHub page to create your own copy of the project.

---

### 2. **Clone Your Fork**

```bash
git clone git@github.com:waltertaya/explain-it-to-me.git
cd explain-it-to-me
```

---

### 3. **Create a Feature Branch**

Use clear and descriptive branch names:

```bash
git checkout -b feature/your-feature-name
```

Examples:

* `feature/add-dark-theme`
* `fix/modal-overflow-bug`
* `ui/improve-animations`

---

## Development Setup

### Required steps:

1. Install dependencies (if any)
2. Add icons to `/icons`
3. In `api.js`, replace:

   ```
   BACKEND_API
   ```

   with your own API

### Load the extension in Chrome:

1. Open: `chrome://extensions/`
2. Enable **Developer mode**
3. Click **Load unpacked**
4. Select the project folder

---

## Coding Standards

To keep code consistent:

* Use clear, readable variable names
* Comment complex logic
* Keep UI styling clean and responsive
* Do not commit your API key
* Follow existing project structure
