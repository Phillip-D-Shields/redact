# Redact 🛡️

**The Local-First Metadata Scrubber for Professionals.**

Redact is a compiled, standalone tool that aggressively sanitizes your files. It destroys hidden metadata (GPS, Author tags, Edit history) by re-encoding file structures, ensuring your anonymity before you share sensitive documents.

**Privacy Guarantee:**
* ❌ No Cloud.
* ❌ No Analytics.
* ❌ No "Phoning Home".
* ✅ 100% Offline Processing.

---

## 🚀 Installation

Redact is a single binary. No Python, Node.js, or dependencies required.

1.  Download the latest release for your OS (Windows/Mac/Linux).
2.  Unzip the folder.
3.  Run `redact` (or `redact.exe`) from your terminal.

---

## 🛠️ Usage

### 1. Manual Scrub (Free)
Clean files one by one. Perfect for occasional use.

```bash
# Clean a single image
./redact scrub -i photo.jpg

# Clean a sensitive PDF
./redact scrub -i confidential.pdf
```
> ### Output: A sanitized file will be created in the ./clean folder with a randomized filename and timestamp (e.g., clean/safe_a9f1b.pdf).

### 2. Advanced: ISP Obfuscation (Free) 🕵️
Prevent Traffic Analysis by ISPs or firewalls.

```bash
# Clean + Pad file size
./redact scrub -i confidential.pdf --pad
```
> WHAT DOES THIS DO? Adds random noise to the file end until it hits a standard "Bucket Size" (1MB, 5MB, 10MB, etc.).

> WHY? Obfuscates the exact file size, making it impossible for network snoopers to fingerprint the file based on packet size.

### 2. Watch Mode (Pro Only) ⚡Turn any folder into a "Magic Privacy Laundromat
```bash
# Monitor your 'Downloads' or 'Dropbox' folder
./redact watch ./my_inbox
```

> ### Any file dropped into ./my_inbox is instantly detected. Metadata is stripped. Clean version appears in ./my_inbox/cleaned. Requires license.key.

## 📦 Supported Formats

| Format | Cleaning Strategy | Safety Level |
| :--- | :--- | :--- |
| **Images (JPG, PNG)** | **Re-encoding:** Decodes to raw pixels and saves as a new file. Removes EXIF, IPTC, and Thumbnails. | 🟢 High |
| **Documents (PDF)** | **Merge/Re-structure:** Migrates pages to a fresh container. Removes Author, Creator, and XML Metadata. | 🟡 Medium |

---

## ⚖️ Disclaimer

**Redact is a privacy tool, not a legal shield.**

While Redact aggressively removes standard metadata, it does not guarantee protection against advanced forensic steganography (like printer dots) or ISP-level traffic analysis.

**Do not use this tool to destroy evidence if you are under a legal preservation order.**

---
© 2026 Redact Privacy.