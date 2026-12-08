"""Run one compiled native test executable and report its process metrics."""
import gzip
import json
import os
import resource
import shutil
import subprocess
import sys
import time

binary = sys.argv[1]
start = time.monotonic_ns()
result = subprocess.run(sys.argv[1:])
elapsed = time.monotonic_ns() - start
peak = resource.getrusage(resource.RUSAGE_CHILDREN).ru_maxrss
metrics = {"elapsed (ms)": elapsed / 1e6, "executable (bytes)": os.path.getsize(binary)}
if sys.platform == "darwin":
    metrics["peak RSS (bytes)"] = peak
elif sys.platform.startswith("linux"):
    metrics["peak RSS (bytes)"] = peak * 1024

with open(binary, "rb") as source, open(binary + ".gz", "wb") as output:
    with gzip.GzipFile(filename="", mode="wb", fileobj=output, compresslevel=9, mtime=0) as compressed:
        shutil.copyfileobj(source, compressed)
    metrics["gzip -9 (bytes)"] = output.tell()
print("package metrics:", json.dumps(metrics))
sys.exit(result.returncode if result.returncode >= 0 else 128 - result.returncode)
