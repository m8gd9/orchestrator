# 🚀 Universal Package Orchestrator

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20Android-blue)](https://github.com/yourusername/orchestrator)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)

**Universal Package Orchestrator** — единый инструмент для автоматической установки и настройки приложений на Windows, Linux и Android. Разработан для R&D и автоматизации DevOps процессов.

---

## 📋 Оглавление

- [Возможности](#-возможности)
- [Требования](#-требования)
- [Установка](#-установка)
- [Использование](#-использование)
  - [Linux (APT/Pacman/DNF)](#linux-aptpacmandnf)
  - [Windows (WinGet/Chocolatey)](#windows-wingetchocolatey)
  - [Android (ADB)](#android-adb)
- [Примеры манифестов](#-примеры-манифестов)
- [Разработка](#-разработка)
- [Лицензия](#-лицензия)

---

## ✨ Возможности

- ✅ **Кросс-платформенность**: Windows, Linux, Android
- ✅ **Множество менеджеров**: WinGet, Chocolatey, APT, Pacman, DNF, ADB
- ✅ **Idempotency**: Проверка установки перед действием
- ✅ **Dry-run режим**: Проверка без изменений
- ✅ **Структурированные логи**: JSON или человекочитаемый формат
- ✅ **Поддержка Wi-Fi ADB**: Беспроводная установка на Android
- ✅ **Расширяемость**: Легко добавлять новые менеджеры
- ✅ **Обработка ошибок**: Graceful failure с сохранением состояния

---

## ⚙️ Требования

| Платформа | Требования |
|-----------|------------|
| **Windows** | - WinGet (встроен в Windows 10/11) или Chocolatey<br>- PowerShell 5.0+ |
| **Linux** | - APT (Debian/Ubuntu), Pacman (Arch) или DNF (Fedora)<br>- Sudo права |
| **Android** | - ADB (Android Platform Tools)<br>- Режим разработчика и отладка по USB/Wi-Fi |

---

## 📦 Установка

### Скачать бинарный файл

```bash
# Linux
curl -L -o orchestrator https://github.com/m8gd9/orchestrator/releases/latest/download/orchestrator-linux-amd64
chmod +x orchestrator

# Windows (в PowerShell)
Invoke-WebRequest -Uri "https://github.com/m8gd9/orchestrator/releases/latest/download/orchestrator-windows-amd64.exe" -OutFile orchestrator.exe
