import subprocess

import sounddevice as sd


def open_bridge(executable):
    # Keep the bridge alive when Ctrl+C interrupts the capture process. The
    # caller closes stdin in finally so the bridge can restore the live patch.
    return subprocess.Popen(
        [str(executable)],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        text=True,
        creationflags=subprocess.CREATE_NEW_PROCESS_GROUP,
    )


def usb_endpoints():
    devices = [
        (i, d)
        for i, d in enumerate(sd.query_devices())
        if sd.query_hostapis(d["hostapi"])["name"] == "Windows WASAPI"
    ]

    def endpoint(name, direction):
        for index, device in devices:
            if device["name"] == f"{name} (IR-200)" and device[f"max_{direction}_channels"] >= 2:
                return index
        raise RuntimeError(f"IR-200 stereo {name} {direction} endpoint is missing. Check VENDOR USB mode and the Windows driver.")

    return endpoint("EFX", "input"), endpoint("DRY", "output")
