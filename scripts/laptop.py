"""Conservative Linux warm recovery of the local QA catalog. No build or pull."""
import fcntl
import json
import os
from pathlib import Path
import subprocess
import sys
import time
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
LOCAL = ROOT / ".qa-local"
DB = "ecomqa23-mongodb-1"
READER = "ecomqa23-reader"
WEB = "ecomqa23-preview"
NETWORK = "ecomqa23-network"
STATE = LOCAL / "preview-owned.json"
ENV = LOCAL / "runtime/backend/services/product-service/.env.example"
PRODUCT = "/products/prod_3f18f5190e8d23c0da986e94"


def metrics():
    mem = {k.rstrip(":"): int(v) // 1024 for k, v, *_ in
           (line.split() for line in Path("/proc/meminfo").read_text().splitlines())}
    disk = os.statvfs(ROOT)
    pressure = Path("/proc/pressure/memory").read_text().splitlines()[1]
    return dict(available=mem["MemAvailable"], swap=mem["SwapTotal"],
                free_swap=mem["SwapFree"], stall=float(pressure.split()[1].split("=")[1]),
                disk=disk.f_bavail * disk.f_frsize // 2**20, inodes=disk.f_favail)


def blockers(m, extra):
    return [name for name, ok in {
        "RAM": m.get("available", 0) >= 1024 + extra,
        "swap": "swap" in m and (m["swap"] == 0 or m.get("free_swap", 0) >= 256),
        "memory pressure": m.get("stall", 100) < 1,
        "disk": m.get("disk", 0) >= 5120,
        "inodes": m.get("inodes", 0) >= 10000,
    }.items() if not ok]


def swap_out_mib():
    for line in Path("/proc/vmstat").read_text().splitlines():
        if line.startswith("pswpout "):
            return int(line.split()[1]) * os.sysconf("SC_PAGE_SIZE") / 2**20
    raise SystemExit("Missing swap activity counter")


def check(extra):
    """Allow brief post-start stalls to clear without starting more work."""
    stable = 0
    baseline = swap_out_mib()
    last_hold = []
    for i in range(31):
        if i:
            time.sleep(1)
        m = metrics()
        reasons = blockers(m, extra)
        if swap_out_mib() - baseline > 16:
            reasons.append("active swap-out")
        if reasons:
            if reasons != ["memory pressure"] or "stall" not in m:
                raise SystemExit(f"Hold {reasons}, {m}. Free capacity and retry.")
            if not last_hold:
                print("Waiting for memory pressure to recover", m, flush=True)
            last_hold = reasons
            stable = 0
            continue
        stable += 1
        if stable == 3:
            print(m, "incremental allowance MiB", extra, flush=True)
            return
    raise SystemExit(f"Hold {last_hold}. Could not verify three stable samples.")


def docker(*args):
    return subprocess.check_output(["docker", *args], text=True, timeout=45).strip()


def inspect(name):
    return json.loads(docker("inspect", name))[0]


def save(ids):
    temp = STATE.with_suffix(".tmp")
    temp.write_text(json.dumps(ids))
    temp.replace(STATE)


def stop(ids):
    for name in (WEB, READER, DB):
        if name not in ids:
            continue
        if inspect(name)["Id"] != ids[name]:
            raise SystemExit("Container replaced, refusing stop")
        if name == DB and set(docker("network", "inspect", NETWORK, "-f",
                                    "{{range .Containers}}{{println .Name}}{{end}}").split()) - {DB}:
            raise SystemExit("MongoDB shared, leaving it running")
        docker("stop", "-t", "30", ids[name])
        del ids[name]
        save(ids)


def launch(ids):
    running = set(docker("ps", "--format", "{{.Names}}").split())
    if running - {DB, WEB, READER}:
        raise SystemExit("Other workloads active. Check capacity and isolation first.")
    for path in (ENV, LOCAL / "indigo.svg"):
        if not path.is_file():
            raise SystemExit("Missing existing QA runtime or image. Do not initialize a new dataset.")
    db = inspect(DB)
    if (db["HostConfig"]["NetworkMode"] != NETWORK or
            not any(v.get("Name") == "ecomqa23_mongodb_data" and v["Destination"] == "/data/db"
                    for v in db["Mounts"]) or
            any(b["HostIp"] != "127.0.0.1" for group in
                db["HostConfig"]["PortBindings"].values() for b in group)):
        raise SystemExit("Unexpected MongoDB identity or port")
    existing = set(docker("ps", "-a", "--format", "{{.Names}}").split())
    for name in (DB, READER, WEB):
        if name in existing and name != DB:
            info = inspect(name)
            if info["Config"]["Labels"].get("local.catalog") != str(ROOT):
                raise SystemExit("Foreign container")
            source = "product-service" if name == READER else "user-app"
            if info["ImageManifestDescriptor"]["digest"] != inspect(f"ecomqa23-{source}-1")["ImageManifestDescriptor"]["digest"]:
                raise SystemExit("Cached image mismatch. Review the QA build before starting.")
        if name in running:
            continue
        check(800 if name == DB else 192)
        if name != DB:
            vm = docker("exec", DB, "grep", "MemAvailable", "/proc/meminfo")
            if int(vm.split()[1]) < 1280 * 1024:
                raise SystemExit("Docker VM low on memory")
        if name not in existing:
            args = ["create", "--pull=never", "--name", name, "--label", f"local.catalog={ROOT}",
                    "--network", NETWORK, "--cpus", "0.75", "--memory", "128m",
                    "--log-opt", "max-size=2m", "--log-opt", "max-file=2"]
            if name == READER:
                # No mutation routes published. The normal publisher keeps its own relay.
                docker(*args, "--env-file", str(ENV), "-e", "PRODUCT_OUTBOX_WORKER_ENABLED=false",
                       "-e", "PRODUCT_MONGO_AUTO_CREATE_COLLECTIONS=false",
                       "ecomqa23-product-service")
            else:
                docker(*args, "-p", "127.0.0.1:3000:8081", "-p", "127.0.0.1:3001:8082",
                       "-p", "127.0.0.1:8080:8080", "-v",
                       f"{ROOT}/scripts/catalog-preview.conf:/etc/nginx/conf.d/default.conf:ro",
                       "-v", f"{LOCAL}/indigo.svg:/opt/indigo.svg:ro",
                       "-e", "NGINX_ENTRYPOINT_WORKER_PROCESSES_AUTOTUNE=",
                       "ecomqa23-user-app")
        info = inspect(name)
        if name != DB and info["ImageManifestDescriptor"]["digest"] != inspect(
                "ecomqa23-product-service-1" if name == READER else "ecomqa23-user-app-1")["ImageManifestDescriptor"]["digest"]:
            raise SystemExit("QA image mismatch")
        ids[name] = info["Id"]
        save(ids)
        docker("start", ids[name])
        for _ in range(30):
            time.sleep(1)
            state = inspect(name)["State"]
            if not state["Running"]:
                raise SystemExit(f"{name} stopped. Check logs")
            if state.get("Health", {}).get("Status", "healthy") == "healthy":
                break
        else:
            raise SystemExit("Health timeout")


def health():
    for _ in range(10):
        try:
            with urllib.request.urlopen("http://127.0.0.1:8080/api/v1" + PRODUCT, timeout=2) as r:
                p = json.load(r)
            if p.get("status") != "published" or p.get("title") != "QA2026122301":
                raise SystemExit("Unexpected product")
            for path in ("3000" + PRODUCT, "3001/indigo.svg"):
                with urllib.request.urlopen("http://127.0.0.1:" + path, timeout=2) as r:
                    if not r.read(1):
                        raise SystemExit("Empty response")
            print("Catalog preview only http://localhost:3000" + PRODUCT)
            return
        except OSError:
            time.sleep(1)
    raise SystemExit("Catalog unavailable")


def main(action):
    print("Preview uses MongoDB, product reader and static User App. No login, search, cart or checkout.")
    print("MiB, pressure % and free inodes", metrics())
    if action == "doctor":
        print("Initial blockers", blockers(metrics(), 192))
        return
    if docker("context", "show") != "desktop-linux" or os.getenv("DOCKER_HOST"):
        raise SystemExit("Expected local Docker Desktop")
    if not LOCAL.is_dir():
        raise SystemExit("Requires the existing isolated QA runtime under .qa-local")
    with (LOCAL / "preview.lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        ids = json.loads(STATE.read_text()) if STATE.exists() else {}
        if action == "stop":
            return stop(ids)
        if action == "plan":
            print("Existing", docker("ps", "--format", "{{.Names}} {{.Status}}"))
            print("Budget 800 MiB for MongoDB then 192 per stage, 1024 reserved. Stops none.")
            return
        if action == "start":
            launch(ids)
        elif action != "health":
            raise SystemExit("Use doctor, plan, start, health or stop")
        health()


if __name__ == "__main__":
    main(sys.argv[1])
