## Links 
- [Official Website](https://redact.manifest-software.co.nz)
- [Releases Page](https://github.com/Phillip-D-Shields/redact/releases)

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
3.  Create a directory and place the binary within and then use it via cli.

---

## 🛠️ Usage

### 1. Manual Scrub (Free)
Clean files one by one. Perfect for occasional use.

```bash
# Clean a single image
./redact scrub -i photo.jpg

# Clean a sensitive PDF
./redact scrub -i confidential.pdf

# Clean a video and remove metadata
./redact scrub -i video.mp4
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

### 3. Aggressive Video Scrubbing (Free) 🕵️
For videos, the `--nuke` flag can be used to aggressively scrub metadata using `exiftool` and `ffmpeg`, this may require the user to download the dependencies `exiftool` and `ffmpeg` onto their machines. Check our [docs page](https://redact.manifest-software.co.nz/docs.html) for help.

```bash
# Aggressively scrub video metadata
./redact scrub -i video.mp4 --nuke
```

> WHAT DOES THIS DO? It uses `exiftool` and `ffmpeg` to remove all possible metadata from the video, including embedded thumbnails and other non-essential data. This is a more thorough cleaning process than the default video scrub.

### 4. Watch Mode (Pro Only) ⚡Turn any folder into a "Magic Privacy Laundromat"
> Watch mode does require a single quick internet connection to verify the Pro license key the first time you use the `watch` command. After a successful check, a token is created locally and the binary will no longer need any internet access.
```bash
# Monitor your 'Downloads' or 'Dropbox' folder
./redact watch ./my_inbox
```

> ### Any file dropped into ./my_inbox is instantly detected. Metadata is stripped. Clean version appears in ./my_inbox/cleaned.

## 📦 Supported Formats

| Format | Cleaning Strategy | Safety Level |
| :--- | :--- | :--- |
| **Images (JPG, PNG)** | **Re-encoding:** Decodes to raw pixels and saves as a new file. Removes EXIF, IPTC, and Thumbnails. | 🟢 High |
| **Documents (PDF)** | **Merge/Re-structure:** Migrates pages to a fresh container. Removes Author, Creator, and XML Metadata. | 🟡 Medium |
| **Video (MP4, MOV, AVI, MKV)** | **Re-encoding:** Re-muxes the video stream into a new container. Removes most metadata. | 🟡 Medium |
| **Video with --nuke** | **Aggressive Scrubbing:** Uses `exiftool` to remove all possible metadata. | 🟢 High |

---

## ⚖️ Disclaimer

**Redact is a privacy tool, not a legal shield.**

While Redact aggressively removes standard metadata, it does not guarantee protection against advanced forensic steganography (like printer dots) or ISP-level traffic analysis.

**Do not use this tool to destroy evidence if you are under a legal preservation order.**

---

## 📜 License

Redact is **proprietary commercial software**.

* **Community Edition:** You are free to use the manual scrubbing features (`scrub`) for personal or commercial purposes at no cost.
* **Pro Edition:** Automation features (`watch`) require a valid license key purchased from Manifest-Software.

**Restrictions:**
You may not reverse engineer, decompile, disassemble, or create derivative works from this software. Redact is not open source.

For full legal terms, please refer to the `LICENSE.txt` file included in your download.

---

© 2026 Redact by [Manifest-Software](https://manifest-software.co.nz).

