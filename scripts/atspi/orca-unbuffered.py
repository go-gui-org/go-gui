#!/usr/bin/env python3
"""Runs Orca so that its debug log can be read in the container.

Orca block-buffers the file, and the container ends it before the last block is
written, which drops the very events under test.

The container has no sound card, and there a call into speech-dispatcher blocks
Orca's main loop after the first utterances, so that it reads no further events.
The calls are replaced by ones that do nothing: the text that Orca would speak
is in the log ("SPEECH OUTPUT") before it reaches them.

Usage: orca-unbuffered.py LOG
"""

import builtins
import runpy
import sys

import speechd

# The caller names the log, in a directory of its own.
LOG = sys.argv[1]
_open = builtins.open


def _line_buffered(file, mode="r", buffering=-1, *args, **kwargs):
    if file == LOG and "b" not in mode:
        buffering = 1
    return _open(file, mode, buffering, *args, **kwargs)


builtins.open = _line_buffered
for _name in ("speak", "char", "key", "sound_icon", "cancel", "stop"):
    setattr(speechd.SSIPClient, _name, lambda *args, **kwargs: None)
sys.argv = ["orca", "--debug-file=" + LOG]
runpy.run_path("/usr/bin/orca", run_name="__main__")
