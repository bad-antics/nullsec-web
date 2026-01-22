<!-- 
SEO Keywords: NullSec Web, web security tools, web vulnerability scanner, SQL injection,
XSS scanner, web pentesting, directory fuzzer, web application security, OWASP tools,
bad-antics, NullSec Framework, web hacking tools, bug bounty tools, security scanner
-->

<div align="center">

# 🌐 NullSec Web

### Advanced Web Application Security Toolkit

[![Discord](https://img.shields.io/badge/🔑_GET_KEYS-discord.gg/killers-5865F2?style=for-the-badge&logo=discord&logoColor=white)](https://discord.gg/killers)
[![GitHub](https://img.shields.io/badge/GitHub-bad--antics-181717?style=for-the-badge&logo=github&logoColor=white)](https://github.com/bad-antics)
[![License](https://img.shields.io/badge/License-NWEB--XXX-red?style=for-the-badge)](LICENSE)

[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)]()
[![Rust](https://img.shields.io/badge/Rust-000000?style=for-the-badge&logo=rust&logoColor=white)]()
[![Lua](https://img.shields.io/badge/Lua-2C2D72?style=for-the-badge&logo=lua&logoColor=white)]()
[![Kotlin](https://img.shields.io/badge/Kotlin-7F52FF?style=for-the-badge&logo=kotlin&logoColor=white)]()

```
    ███▄    █  █    ██  ██▓     ██▓      ██████ ▓█████  ▄████▄  
    ██ ▀█   █  ██  ▓██▒▓██▒    ▓██▒    ▒██    ▒ ▓█   ▀ ▒██▀ ▀█  
   ▓██  ▀█ ██▒▓██  ▒██░▒██░    ▒██░    ░ ▓██▄   ▒███   ▒▓█    ▄ 
   ▓██▒  ▐▌██▒▓▓█  ░██░▒██░    ▒██░      ▒   ██▒▒▓█  ▄ ▒▓▓▄ ▄██▒
   ▒██░   ▓██░▒▒█████▓ ░██████▒░██████▒▒██████▒▒░▒████▒▒ ▓███▀ ░
   ░ ▒░   ▒ ▒ ░▒▓▒ ▒ ▒ ░ ▒░▓  ░░ ▒░▓  ░▒ ▒▓▒ ▒ ░░░ ▒░ ░░ ░▒ ▒  ░
     ░    ░    ░   ░   ░         ░            ░   ░   ░        
   ▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄
   █░░░░░░░░░░░░░░░░░░░ W E B ░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░█
   ▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀▀
                       bad-antics
```

### 🔓 **[Join discord.gg/killers](https://discord.gg/killers)** for premium features!

</div>

---

## 🎯 Features

| Tool | Language | Description | Free | Premium |
|------|----------|-------------|------|---------|
| **dirfuzz** | Go | Directory/file bruteforcer | ✅ | 🔥 |
| **sqlmap-ng** | Rust | SQL injection detection | ✅ | 🔥 |
| **xsshunter** | Go | XSS vulnerability scanner | ✅ | 🔥 |
| **paraminer** | Go | Parameter discovery | ✅ | 🔥 |
| **crawler** | Rust | Deep web crawler | ✅ | 🔥 |
| **httpprobe** | Go | HTTP probing & fingerprint | ✅ | 🔥 |

---

## 📁 Structure

```
nullsec-web/
├── go/
│   ├── dirfuzz/         # Directory fuzzer
│   ├── xsshunter/       # XSS scanner
│   ├── paraminer/       # Parameter mining
│   └── httpprobe/       # HTTP prober
├── rust/
│   ├── sqlmap_ng/       # SQLi detection
│   ├── crawler/         # Web crawler
│   └── vulnscan/        # Vulnerability scanner
├── python/
│   ├── jwt_exploit.py   # JWT exploitation
│   ├── ssrf_scan.py     # SSRF detection
│   ├── header_inject.py # Header injection
│   └── cors_check.py    # CORS misconfiguration
└── wordlists/
    ├── directories.txt  # Common directories
    ├── parameters.txt   # Common parameters
    └── payloads/        # Attack payloads
```

---

## 🚀 Quick Start

```bash
# Directory fuzzing
./dirfuzz -u https://target.com -w wordlists/directories.txt

# SQL injection scan
./sqlmap-ng -u "https://target.com/page?id=1" --dbs

# XSS hunting
./xsshunter -u https://target.com -w wordlists/xss.txt

# Parameter discovery
./paraminer -u https://target.com --all

# Web crawling
./crawler -u https://target.com -d 3 -o urls.txt
```

---

## 🔧 Tool Details

### dirfuzz (Go) - Directory Fuzzer

Features:
- Recursive scanning
- Extension fuzzing
- Custom wordlists
- Response filtering
- Rate limiting

```bash
# Basic scan
./dirfuzz -u https://target.com -w common.txt

# With extensions
./dirfuzz -u https://target.com -w files.txt -x php,asp,jsp

# Recursive + filtered
./dirfuzz -u https://target.com -w dirs.txt -r -fc 404,403

# High speed
./dirfuzz -u https://target.com -w big.txt -t 100 --rate 1000
```

### sqlmap-ng (Rust) - SQLi Scanner

Detection methods:
- Boolean-based blind
- Time-based blind
- Error-based
- UNION query
- Stacked queries

```bash
# Auto detection
./sqlmap-ng -u "https://target.com/item?id=1"

# Specific technique
./sqlmap-ng -u "https://target.com/item?id=1" --technique=BT

# Database enumeration
./sqlmap-ng -u "https://target.com/item?id=1" --dbs --tables

# Data extraction
./sqlmap-ng -u "https://target.com/item?id=1" -D dbname -T users --dump
```

---

## ⚠️ Legal Disclaimer

**For authorized security testing only.** Only test applications you have permission to assess.

---

<div align="center">

**NullSec Framework** | [GitHub](https://github.com/bad-antics) | [Discord](https://discord.gg/killers)

</div>
