"""Write a minimal read-only guest inventory from the local Proxmox API."""
import json
import subprocess
from pathlib import Path

result = subprocess.run(
    ["/usr/bin/pvesh", "get", "/cluster/resources", "--type", "vm", "--output-format", "json"],
    check=True, capture_output=True, timeout=20,
)
rows = [{key: item.get(key) for key in ("vmid","type","name","status")}
        for item in json.loads(result.stdout) if item.get("type") in ("qemu","lxc")]
path = Path("/run/nexus-guests/new")
path.write_text(json.dumps(rows),encoding="utf-8")
path.chmod(0o644)
path.replace(path.with_name("list.json"))
