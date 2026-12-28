"""Switch the local Compose project between focused workflows."""
import argparse
import json
import os
import secrets
from pathlib import Path
import subprocess
import webbrowser

ROOT = Path(__file__).resolve().parents[1]
# List direct workflow requirements here. Compose supplies their dependencies.
CATALOG = ["seller-dashboard", "cms-service", "search-service", "session-service"]
SHOPPING = [
    "user-app", "order-service", "wishlist-service", "cms-service",
    "search-service", "session-service", "recommendation-service",
]
MODES = {
    "seller": [*CATALOG, "order-service"],
    "user": SHOPPING,
    "qa": [
        *SHOPPING, "mock-payment", "seller-dashboard", "session-analytics-dashboard",
        "superadmin-service", "superadmin-panel",
    ],
    "analytics": ["session-analytics-dashboard", "session-service"],
    "admin": ["superadmin-panel", "superadmin-service", "search-service"],
    "catalog": CATALOG,
    "buyer": ["user-app", "search-service", "session-service"],
    "cms": ["seller-dashboard", "user-app", "cms-service", "product-service", "session-service"],
    "checkout": SHOPPING,
}
COMPOSE = ["docker", "compose", "-f", "docker-compose.yml", "-f", "compose.modes.yml"]


def compose(*args, capture=False):
    result = subprocess.run(COMPOSE + list(args), cwd=ROOT, check=True,
                            stdout=subprocess.PIPE if capture else None, text=True)
    return result.stdout


def dependencies(services, roots):
    """Follow Compose dependencies so databases and migration jobs start with the selected screen."""
    selected = set()
    pending = list(roots)
    while pending:
        name = pending.pop()
        if name not in selected:
            selected.add(name)
            pending.extend(services[name].get("depends_on", {}))
    return selected


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=[*MODES, "stop"])
    parser.add_argument("--plan", action="store_true", help="show selected services before starting Docker")
    parser.add_argument("--open", action="store_true", help="open the selected role after startup")
    args = parser.parse_args()
    os.environ.setdefault("COMPOSE_PARALLEL_LIMIT", "1")
    if args.mode == "qa":
        os.environ["QA_WEBHOOK_KEY"] = secrets.token_hex(32)
        COMPOSE.extend(["-f", "compose.qa.yml"])
    roots = MODES.get(args.mode, [])
    services = json.loads(compose("--profile", "*", "config", "--format", "json", capture=True))["services"]
    selected = dependencies(services, roots)
    print("Selected:", ", ".join(sorted(selected)) or "none", flush=True)
    if args.plan:
        return
    os.environ["MODE_READY_SERVICES"] = ",".join(sorted(
        name.removesuffix("-service") for name in selected if name.endswith("-service")
    ))
    # The optional sidecar shares the payment container's network namespace.
    # Stop it before switching back to a stack without the QA overlay.
    if args.mode != "qa":
        os.environ["QA_WEBHOOK_KEY"] = secrets.token_hex(32)
        qa_files = ("-f", "compose.qa.yml")
        if compose(*qa_files, "ps", "--status", "running", "-q", "mock-payment", capture=True).strip():
            compose(*qa_files, "stop", "mock-payment")
    output = compose("--profile", "*", "ps", "--status", "running", "--services", capture=True)
    # Compose may print a blank line or list orphan containers from an older checkout.
    running = {name for line in output.splitlines() if (name := line.strip()) in services and name}
    # Stop containers from the previous role. Their named volumes keep the saved data.
    extra = sorted(running - selected)
    if extra:
        compose("--profile", "*", "stop", *extra)
    if roots:
        try:
            compose("up", "-d", "--build", "--wait", "--wait-timeout", "600", *roots)
        except subprocess.CalledProcessError:
            jobs = sorted(name for name in selected
                          if name.startswith("migrate-") or name == "init-mysql-databases")
            if jobs:
                subprocess.run(COMPOSE + ["logs", "--no-color", "--tail", "40", *jobs], cwd=ROOT)
            raise
        if args.open:
            ports = {"seller-dashboard": 3001, "user-app": 3000, "superadmin-panel": 3003,
                     "session-analytics-dashboard": 3002}
            url = f"http://localhost:{ports[roots[0]]}"
            print(f"Ready: {url}", flush=True)
            webbrowser.open(url)


if __name__ == "__main__":
    try:
        main()
    except FileNotFoundError:
        raise SystemExit("Install Docker Desktop or Docker Engine with Compose v2.24.4 or later.")
    except subprocess.CalledProcessError as exc:
        raise SystemExit(exc.returncode)
