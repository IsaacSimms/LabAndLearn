# Omarchy Headless Remote-SSH & GPU Box Setup

**Date:** 2026-12-27
**Type:** setup
**Environment / Systems:** Acer Predator Helios 300 (16GB RAM, NVIDIA RTX 3050 4GB VRAM), Omarchy Linux (Arch + Hyprland), macOS client, Tailscale

## TL;DR

Repurposed an Acer Predator Helios 300 from Fedora to a full-disk Omarchy Linux install and configured it as a Tailscale-accessible remote-SSH, Docker, and CUDA/Ollama GPU host controlled from macOS. Resolved Acer BIOS Secure Boot restrictions, Hyprland input/navigation quirks, headless lid-close suspend behavior, and Arch CUDA packaging (`ollama-cuda`) so the laptop runs unattended GPU and Linux workloads with the lid closed.

## Context & Goal

An older Acer Predator Helios 300 gaming laptop (16GB RAM, NVIDIA RTX 3050 4GB VRAM) previously running Fedora was sitting idle. The goal was to wipe and reinstall it with Omarchy Linux and turn it into a low-friction, remotely accessible Linux + NVIDIA compute box over Tailscale for SSH development, containerized GPU workloads, and unattended local model/batch runs controlled from a Mac.

## Key Points Explored

- **Flashing & UEFI prep from Fedora:** Downloaded the x86_64 Omarchy ISO from `omarchy.org` and flashed it to USB from Fedora (`dd` / Fedora Media Writer).
- **Acer Predator BIOS hurdles:**
  - Selecting the USB from the `F12` Boot Menu initially failed with `Secure boot fail`.
  - On Acer InsydeH2O BIOS, **Secure Boot** is grayed out until a temporary **Supervisor Password** is set under the **Security** tab, which unlocks disabling Secure Boot under **Boot** (with `F12 Boot Menu` enabled under **Main**; `Ctrl+S` on Main reveals hidden Intel VMD/SATA settings if NVMe drives are invisible).
- **Omarchy / Hyprland onboarding & usability:**
  - The first-boot "setup your agent" prompt is optional and only binds a global hotkey (`Super + Shift + Ctrl + A`, configurable via `Super + Space` → Setup → Defaults → Agent) to launch a CLI coding agent in a terminal.
  - Core window/editor navigation: `Super + Return` (terminal), `Super + Space` (menu), `Super + W` (close window), `Super + K` (hotkey sheet), Neovim `:wq` / `:q!`.
  - Inverted trackpad scrolling fixed via `Super + Space` → **Setup → Input** (`~/.config/hypr/input.lua` or `~/.config/hypr/input.conf`) by toggling `natural_scroll` inside the `touchpad` block.
- **Resource & GPU constraints on RTX 3050 (4GB VRAM):**
  - Hyprland idles at negligible CPU and ~0.8–1.2GB RAM; on Optimus laptops it renders on the iGPU, leaving ~4GB VRAM free on the 3050 for CUDA/Ollama/Whisper.
  - On Arch Linux, the base `ollama` package is CPU-only; **`ollama-cuda`** is required for NVIDIA GPU acceleration.
  - Full-disk LUKS encryption blocks unattended remote reboots until the passphrase is entered on the physical keyboard (unless TPM 2.0 auto-unlock is enrolled).
  - 4GB VRAM comfortably runs 2B–4B quantized LLMs, embeddings, and `faster-whisper` on GPU; 7B–8B quantized models spill partially into system RAM and fit unattended batch runs.

## Decisions & Outcomes

All post-install setup steps were completed:

1. **Full-disk Omarchy install:** Disabled Secure Boot via temporary Acer Supervisor Password, booted the Omarchy USB via `F12`, and installed Omarchy full-disk on the internal SSD (replacing Fedora).
2. **Trackpad & desktop basics:** Fixed trackpad scroll direction (`natural_scroll` in `~/.config/hypr/input.lua` / `input.conf`).
3. **Remote access (SSH + Tailscale + `tmux`):** Installed `openssh`, `tailscale`, and `tmux` (`pacman -S --needed`), enabled `sshd` and `tailscaled`, and joined the tailnet (`sudo tailscale up`).
4. **Passwordless macOS SSH workflow:** Copied the Mac's `ed25519` public key (`ssh-copy-id`) and configured a `Host predator` entry in `~/.ssh/config` on macOS (with `ServerAliveInterval 60`) for one-word SSH and VS Code Remote-SSH access.
5. **Headless lid-close operation:** Added `/etc/systemd/logind.conf.d/lid.conf` setting `HandleLidSwitch=ignore`, `HandleLidSwitchExternalPower=ignore`, and `HandleLidSwitchDocked=ignore`, reloaded via `sudo systemctl kill -s HUP systemd-logind`.
6. **NVIDIA + Docker + Ollama GPU stack:**
   - Verified the RTX 3050 and idle VRAM via `nvidia-smi`; enabled `nvidia-persistenced`.
   - Installed `docker`, `nvidia-container-toolkit`, and `ollama-cuda`; ran `sudo nvidia-ctk runtime configure --runtime=docker`, added user to the `docker` group, and enabled `docker` and `ollama` systemd services.
7. **Verification:** Smoke-tested GPU inference (`ollama run qwen2.5:3b` with `watch -n 1 nvidia-smi`), verified GPU passthrough inside Docker (`docker run --rm --gpus all nvidia/cuda:12.4.1-base-ubuntu22.04 nvidia-smi`), and established `tmux` sessions for persistent unattended runs.

## Open Questions / Next Steps

- Remove the temporary Acer BIOS Supervisor Password (Security → Set Supervisor Password → blank new password) if still set.
- Enroll TPM 2.0 LUKS unlock only if unattended remote reboots become necessary.
- Optionally cap GPU power (`sudo nvidia-smi -pl <watts>`) if overnight GPU runs get loud.
- Avoid running `sudo pacman -Syu` immediately before tight deadlines since Arch kernel + NVIDIA updates occasionally require a reboot.

## Artifacts

- `/Users/isaacsimms/Desktop/repos/LabAndLearn/GenInfra/HomeLab/tailscalebox/docs/` — Project docs scaffold (`artifacts/`, `recaps/`, `handoffs/`, `checks/`, `research/`, `misc/`).
- Omarchy host configs: `/etc/systemd/logind.conf.d/lid.conf`, `~/.config/hypr/input.lua` (or `input.conf`).
- macOS client config: `~/.ssh/config` (`Host predator`).
