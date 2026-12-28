# tailscalebox — Context & Architecture Reference

Operational workspace and documentation root for `predator`, a repurposed Acer Predator Helios 300 running Omarchy Linux (Arch + Hyprland) as a Tailscale-accessible remote-SSH, GPU Docker, and local LLM (`ollama-cuda`) compute host controlled from macOS. It is used for native Linux development, containerized GPU workloads, and unattended local model batch runs without burdening the primary MacBook Pro.

---

## Stack

| Layer | Technology |
|-------|-----------|
| Hardware | Acer Predator Helios 300 — 16GB system RAM, Intel/AMD iGPU + NVIDIA GeForce RTX 3050 Mobile (4GB VRAM, 73W cap) |
| Host OS | Omarchy Linux (Arch Linux base + Hyprland Wayland compositor, LUKS full-disk encryption) |
| GPU Driver / CUDA | NVIDIA driver `620.85.02`, CUDA UMD `13.5`, `nvidia-persistenced` enabled |
| Container Runtime | Docker + `nvidia-container-toolkit` (`docker` group assigned to `isaacsimms`) |
| Local Inference | `ollama-cuda` (Arch CUDA build; plain `ollama` is CPU-only) serving `gemma4:12b` (~7.6GB, Google DeepMind) |
| Networking / Access | Tailscale (`tailscaled`, host IP `100.69.249.103`), OpenSSH (`sshd`), `tmux` |
| Client | macOS (`Isaacs-MacBook-Pro`), Tailscale macOS app, `~/.ssh/id_ed25519`, `~/.ssh/config` alias `predator` |

---

## Project Structure

```
tailscalebox/
├── Context.md                                              — This ground-truth host & workspace reference
└── docs/
    ├── artifacts/                                          — Execution plans (empty)
    ├── checks/                                             — Verification reports (empty)
    ├── handoffs/
    │   └── 2026-12-27-predator-tailscalebox-user-handoff.md — Concise day-to-day user reference & session handoff
    ├── misc/                                               — Miscellaneous notes (empty)
    ├── recaps/
    │   ├── 2026-12-27-omarchy-tailscale-gpu-box-setup.md   — Initial BIOS/USB install & host setup recap
    │   └── 2026-12-27-mac-ssh-gemma4-sleep-fix.md          — Mac SSH, gemma4:12b swap & hypridle fix recap
    └── research/                                           — Research notes (empty)
```

---

## Host & Access Architecture

### Network & SSH Path

```
macOS (ssh predator / VS Code Remote-SSH)
  ──▶ ~/.ssh/config (Host predator → isaacsimms@100.69.249.103, id_ed25519, ServerAliveInterval 60)
  ──▶ Tailscale mesh VPN
  ──▶ predator:22 (sshd, key auth via ~/.ssh/authorized_keys)
```

### GPU & Memory Topology

- **Optimus split:** Hyprland renders on the integrated GPU, leaving the RTX 3050 at `2MiB / 4096MiB` (`Disp.A: Off`, `Persistence-M: On`, ~42°C idle).
- **Inference memory budget:** Models up to ~3.3GB run 100% in VRAM; larger batch models like `gemma4:12b` (~7.6GB) place hot layers on the 3050 and spill remaining layers into the 16GB system RAM.

### Headless Power & Boot Invariants

- **Lid-close ignore:** `/etc/systemd/logind.conf.d/lid.conf` sets `HandleLidSwitch=ignore`, `HandleLidSwitchExternalPower=ignore`, and `HandleLidSwitchDocked=ignore`.
- **Idle-suspend block:** `sleep.target`, `suspend.target`, `hibernate.target`, and `hybrid-sleep.target` are masked via `systemctl mask` because Omarchy's `hypridle` does not treat SSH activity as desktop input and would otherwise suspend the host mid-session.
- **BIOS / LUKS boot constraint:** Secure Boot is disabled (required a temporary Acer InsydeH2O Supervisor Password). Because Omarchy uses LUKS full-disk encryption without TPM 2.0 auto-unlock enrolled, any reboot or power-on requires entering the disk passphrase on the laptop's physical keyboard before `sshd` and `tailscaled` start.

### Host-Side & Client-Side Config Files

| Location | File | Purpose |
|----------|------|---------|
| macOS | `~/.ssh/config` (`chmod 600`) | Defines `Host predator` (`100.69.249.103`, user `isaacsimms`, `id_ed25519`, `ServerAliveInterval 60`) |
| macOS | `~/.ssh/id_ed25519` / `.pub` | Passwordless SSH keypair authorized on `predator` |
| `predator` | `/etc/systemd/logind.conf.d/lid.conf` | Disables suspend on lid close |
| `predator` | `~/.config/hypr/input.lua` (or `input.conf`) | Hyprland `touchpad.natural_scroll` fix |

---

## Operational Constraints & Conventions

- **Model origin policy:** Non-Chinese open-weight models only (Google `gemma4`, Microsoft `phi4`, OpenAI `gpt-oss`, Mistral `ministral-3`, Meta `llama`, Nomic `nomic-embed-text`).
- **Session persistence:** Foreground SSH commands terminate when SSH disconnects. Always wrap long model runs or batch jobs in `tmux`.
- **Gaming coexistence:** Installed games only consume disk space and cause no idle degradation; do not run Ollama/Docker GPU jobs while gaming, and fully quit Steam/launchers afterward so they release RAM/VRAM.
- **System updates:** Avoid running `sudo pacman -Syu` immediately before tight deadlines — Arch kernel and NVIDIA driver updates occasionally require a reboot (and physical LUKS unlock).
- **Ollama API:** Exposed locally on `predator` at `http://localhost:11434` (OpenAI-compatible endpoint at `/v1`).

---

## Dev Commands

```bash
# Connect from macOS (passwordless)
ssh predator

# Force-escape a frozen SSH session (on macOS)
# Press Enter, type ~., press Enter

# Persistent session for unattended jobs (on predator)
tmux new -s work          # detach: Ctrl+B then D
tmux ls
tmux attach -t work

# Ollama model operations (on predator)
ollama list
ollama run gemma4:12b "Say hello in one sentence."
ollama ps                 # verify GPU vs CPU/RAM split
ollama stop gemma4:12b    # immediately unload from VRAM/RAM

# GPU, memory, and container checks (on predator)
nvidia-smi
free -h
docker run --rm --gpus all nvidia/cuda:12.4.1-base-ubuntu22.04 nvidia-smi

# Clean power control (on predator)
sudo poweroff
sudo reboot               # requires physical LUKS passphrase on boot

# Re-enable sleep targets if ever needed (on predator)
sudo systemctl unmask sleep.target suspend.target hibernate.target hybrid-sleep.target
```
