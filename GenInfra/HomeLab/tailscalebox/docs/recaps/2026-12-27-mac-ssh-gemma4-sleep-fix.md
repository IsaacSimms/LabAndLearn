# Mac Tailscale SSH, Gemma 4 12B Swap, and Idle-Suspend Fix

**Date:** 2026-12-27
**Type:** setup
**Environment / Systems:** macOS client (`Isaacs-MacBook-Pro`), Acer Predator Helios 300 (`100.69.249.103`, Host alias `predator`, Omarchy Linux, 16GB RAM, RTX 3050 4GB VRAM), Tailscale, Ollama (`ollama-cuda`)

## TL;DR

Completed the macOS side of the Tailscale + passwordless SSH workflow (`ssh predator`), verified the RTX 3050 is completely free of desktop VRAM overhead (`2MiB / 4096MiB`), swapped the test model (`qwen2.5:3b`) for Google DeepMind's `gemma4:12b`, and permanently fixed an idle-suspend drop caused by Omarchy's `hypridle` daemon by masking systemd sleep targets.

## Context & Goal

Following the initial Omarchy host install captured in [2026-12-27-omarchy-tailscale-gpu-box-setup.md](../recaps/2026-12-27-omarchy-tailscale-gpu-box-setup.md), the remaining work was connecting the Mac over Tailscale with passwordless SSH, confirming clean GPU/VRAM availability, replacing the smoke-test model with a stronger non-Chinese model for unattended batch work, and resolving any remote-access reliability issues.

## Key Points Explored

- **Power-down & reboot behavior:** Clean shutdown (`sudo poweroff`) preserves all enabled systemd services (`sshd`, `tailscaled`, `docker`, `ollama`, `nvidia-persistenced`) and `lid.conf`, but Omarchy's LUKS encryption requires entering the disk passphrase on the physical keyboard at boot before SSH/Tailscale come online, and active `tmux` sessions stop on shutdown.
- **GPU & VRAM verification:** `nvidia-smi` over `ssh predator` confirmed `NVIDIA GeForce RTX 3050`, `Persistence-M: On`, `Disp.A: Off`, `42C`, `2MiB / 4096MiB` used (`No running processes found`) — confirming Hyprland stays on the iGPU and leaves the full 4GB VRAM free.
- **Model selection (non-Chinese, unattended batch quality on 16GB RAM + 4GB VRAM):** Evaluated US/EU Ollama models (`gemma4:12b`, `phi4`, `gpt-oss:20b`, `ministral-3:14b`). Selected **`gemma4:12b`** (~7.6GB, Google DeepMind, multimodal, 256K context) as the primary model.
- **Idle-suspend SSH freeze:** During `ollama pull gemma4:12b`, the SSH terminal froze on `pulling manifest` (unresponsive to `Ctrl+C`) and port 22 timed out. Root cause: `logind.conf` ignored lid-close, but Omarchy's Wayland idle daemon (`hypridle`) still triggered `systemctl suspend` because SSH input does not reset desktop idle timers.
- **Gaming coexistence:** Installed games cause zero idle degradation (disk space only); avoid running Ollama/GPU batch jobs while actively gaming and fully quit Steam/launchers afterward so they don't hold VRAM.

## Decisions & Outcomes

1. **macOS Tailscale & SSH keypair:** Installed Tailscale on macOS, generated `~/.ssh/id_ed25519` + `.pub`, copied the public key to `isaacsimms@100.69.249.103` via `ssh-copy-id`, and added `Host predator` to `~/.ssh/config` (`chmod 600 ~/.ssh/config`, `ServerAliveInterval 60`).
2. **Prevented idle suspend permanently:** Escaped the frozen SSH session (`Enter` → `~.` → `Enter`), woke the laptop, and masked all systemd sleep targets on `predator`:
   ```bash
   sudo systemctl mask sleep.target suspend.target hibernate.target hybrid-sleep.target
   ```
3. **Swapped Ollama model & verified:** Removed `qwen2.5:3b` (`ollama rm qwen2.5:3b`), pulled `gemma4:12b` (`ollama pull gemma4:12b`), and passed the smoke test (`ollama run gemma4:12b "Say hello in one sentence."`).

## Artifacts

- `~/.ssh/id_ed25519` & `~/.ssh/id_ed25519.pub` (macOS) — Passwordless SSH keypair installed on `predator`.
- `~/.ssh/config` (macOS, `chmod 600`) — `Host predator` (`100.69.249.103`, user `isaacsimms`, `ServerAliveInterval 60`).
- [2026-12-27-omarchy-tailscale-gpu-box-setup.md](./2026-12-27-omarchy-tailscale-gpu-box-setup.md) — Prior setup recap.
- [2026-12-27-predator-tailscalebox-user-handoff.md](../handoffs/2026-12-27-predator-tailscalebox-user-handoff.md) — Concise user quick-reference and session handoff.
