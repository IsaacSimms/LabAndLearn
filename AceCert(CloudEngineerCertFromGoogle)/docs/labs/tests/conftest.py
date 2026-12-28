"""Pytest configuration ensuring `docs/labs/` is importable for all Python lab tests."""

from __future__ import annotations

import importlib.util
from pathlib import Path
import sys
from types import ModuleType

LABS_ROOT = Path(__file__).resolve().parent.parent
if str(LABS_ROOT) not in sys.path:
    sys.path.insert(0, str(LABS_ROOT))


def load_module_from_path(module_name: str, file_path: Path) -> ModuleType:
    spec = importlib.util.spec_from_file_location(module_name, str(file_path))
    if spec is None or spec.loader is None:
        raise ImportError(f"Could not load spec for {module_name} at {file_path}")
    module = importlib.util.module_from_spec(spec)
    sys.modules[module_name] = module
    spec.loader.exec_module(module)
    return module
