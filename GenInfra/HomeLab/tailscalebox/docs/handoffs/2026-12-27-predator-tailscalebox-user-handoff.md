### Implementation — Thread Handoff Document

> **Handoff Mode: Implementation**
> **Receiving agent job: Resume and continue**

---

### 1. Thread Purpose

This handoff documents how to connect to, operate, and run workloads on the repurposed Acer Predator Helios 300 (`predator` / `tailscalebox`), an Omarchy Linux + NVIDIA RTX 3050 box reachable over Tailscale from macOS. It serves as both a concise day-to-day user reference and a clean starting point for any future agent session working on this host.

---

### 2. Stack & Environment

- **Remote host:** Acer Predator Helios 300 — 16GB RAM, NVIDIA RTX 3050 Mobile (4GB VRAM, CUDA 13.5 / driver 620.85.02), Omarchy Linux (Arch + Hyprland).
- **Network / SSH:** Tailscale IP `100.69.249.103`, SSH alias `predator`, Linux user `isaacsimms`, macOS key `~/.ssh/id_ed25519`.
- **Services enabled on boot:** `sshd`, `tailscaled`, `docker` (with `nvidia-container-toolkit`), `ollama` (`ollama-cuda`), `nvidia-persistenced`.
- **Installed model:** `gemma4:12b` (~7.6GB, Google DeepMind, multimodal).

---

### 3A. What Was Accomplished

1. Wiped Fedora and installed Omarchy Linux full-disk (Secure Boot disabled via Acer BIOS Supervisor Password).
2. Enabled `sshd`, `tailscaled`, `tmux`, `docker`, `nvidia-container-toolkit`, `nvidia-persistenced`, and `ollama-cuda` on `predator`.
3. Configured macOS Tailscale + passwordless SSH (`~/.ssh/id_ed25519` + `Host predator` in `~/.ssh/config`).
4. Disabled lid-close suspend (`/etc/systemd/logind.conf.d/lid.conf`) and masked all systemd sleep targets (`sleep`, `suspend`, `hibernate`, `hybrid-sleep`) so `hypridle` cannot sleep the box during SSH sessions.
5. Confirmed `nvidia-smi` shows `2MiB / 4096MiB` idle VRAM, removed `qwen2.5:3b`, pulled `gemma4:12b`, and verified `ollama run gemma4:12b`.

---

### 4A. Current State

The box is **fully operational and ready to use** from macOS over Tailscale.

#### Day-to-Day Quick Reference (Run on Mac)

```bash
# Connect (passwordless, from anywhere Tailscale is on)
ssh predator

# Disconnect cleanly (from inside predator)
exit        # or Ctrl+D

# Force-escape a frozen SSH session (on Mac)
# Press Enter, then type: ~.  then press Enter
```

*(VS Code Remote-SSH: open Command Palette → `Remote-SSH: Connect to Host...` → select `predator`.)*

#### Running Long / Unattended Jobs (`tmux` on `predator`)

Without `tmux`, foreground commands belong to your SSH session and die (`SIGHUP`) when you close the terminal or shut down your Mac. `tmux` runs a persistent server on `predator` so your SSH window is just a detachable viewer:

```bash
# Start a named persistent session (prefix with TERM=xterm-256color when connecting from Ghostty)
TERM=xterm-256color tmux new -s work

# Start your script/model run, then detach cleanly: Ctrl+B, then D
# (Closing SSH or shutting down your Mac also detaches without stopping the job)

TERM=xterm-256color tmux ls              # list active sessions
TERM=xterm-256color tmux attach -t work  # reattach to live output later
tmux kill-session -t work                # stop a session when finished
```

*(Permanent Ghostty fix so you don't need `TERM=xterm-256color`: install `sudo pacman -S --needed ghostty-terminfo` on `predator`, or add `SetEnv TERM=xterm-256color` under `Host predator` in Mac `~/.ssh/config`.)*

#### Running Models, GPU Checks, and Docker (on `predator`)

```bash
ollama run gemma4:12b "Your prompt here"   # run Gemma 4 12B
ollama list                                # list installed models
ollama ps                                  # check GPU vs CPU/RAM split of loaded model
ollama stop gemma4:12b                     # immediately free VRAM/RAM
nvidia-smi                                 # check GPU temp, wattage, VRAM usage
free -h                                    # check system RAM / swap usage
docker run --rm --gpus all <image> <cmd>   # run a GPU container
```

#### Powering Down & Rebooting

```bash
sudo poweroff     # clean shutdown over SSH
sudo reboot       # reboot (requires typing LUKS passphrase on laptop keyboard)
```

---

### 5. Key Decisions & Rationale

| Decision | Rationale |
|----------|-----------|
| Keep Omarchy (Arch + Hyprland) instead of Ubuntu Server | Hyprland stays on the iGPU (`2MiB` used on the 3050), so full 4GB VRAM stays free while keeping a usable desktop if needed. |
| Mask systemd sleep/suspend targets | Omarchy's `hypridle` ignores SSH activity and suspends the laptop even with `HandleLidSwitch=ignore`. |
| Use `ollama-cuda` + `gemma4:12b` | Arch's plain `ollama` is CPU-only; `gemma4:12b` (~7.6GB, non-Chinese) gives high batch quality across 4GB VRAM + 16GB RAM. |
| Match Mac `~/.ssh/config` alias `predator` with `ServerAliveInterval 60` | One-word terminal and VS Code Remote-SSH access with keepalive protection. |

---

### 6. Blockers & Open Questions

- None blocking daily use.
- **LUKS reboot constraint:** Full-disk encryption requires entering the passphrase on the physical laptop keyboard after a reboot or power-on before SSH/Tailscale start.

---

### 7. Next Steps (Ordered)

1. Use `ssh predator` (and `tmux`) for MCS Linux dev, Docker GPU containers, or unattended `gemma4:12b` batch jobs.
2. *(Optional)* Add `faster-whisper` or `nomic-embed-text` (`ollama pull nomic-embed-text`) when ready for MCS lecture transcription or local document search.
3. *(Optional)* Clear the temporary Acer BIOS Supervisor Password (Security → Set Supervisor Password → blank) and enroll TPM 2.0 LUKS unlock if unattended remote reboots are ever needed.
4. *(Optional)* If overnight GPU runs get loud, cap GPU power via `sudo nvidia-smi -pl <watts>`.

---

### 8. Must-Knows for the New Thread

- **Ghostty + `tmux` terminfo:** Connecting from Ghostty sets `TERM=xterm-ghostty`, which `tmux` rejects until either `ghostty-terminfo` is installed on `predator` or `SetEnv TERM=xterm-256color` is added under `Host predator` in Mac `~/.ssh/config`.
- **User preference:** Non-Chinese open-weight models only (Google `gemma4`, Microsoft `phi4`, OpenAI `gpt-oss`, Mistral `ministral-3`, Meta `llama`).
- **4GB VRAM + 16GB RAM budget:** `gemma4:12b` splits across GPU + RAM; avoid running heavy games simultaneously with Ollama/Docker GPU jobs, and quit Steam/launchers after gaming.
- **Updates:** Avoid `sudo pacman -Syu` right before tight deadlines since Arch kernel + NVIDIA updates occasionally require a reboot (and physical LUKS unlock).
- **Re-enabling sleep later:** `sudo systemctl unmask sleep.target suspend.target hibernate.target hybrid-sleep.target`.

---

### 9. Relevant Artifacts

- [2026-12-27-omarchy-tailscale-gpu-box-setup.md](../recaps/2026-12-27-omarchy-tailscale-gpu-box-setup.md) — Initial Omarchy install & base host setup recap.
- [2026-12-27-mac-ssh-gemma4-sleep-fix.md](../recaps/2026-12-27-mac-ssh-gemma4-sleep-fix.md) — Mac SSH, `gemma4:12b` swap, and `hypridle` sleep-fix recap.
- `~/.ssh/config` (macOS) — `Host predator` connection definition.
- `/etc/systemd/logind.conf.d/lid.conf` (`predator`) — Lid-close ignore config.
