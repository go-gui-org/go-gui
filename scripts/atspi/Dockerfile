# Headless AT-SPI test image for the Linux accessibility bridge (#1677).
#
# It holds the real accessibility stack, so the bridge can be run against it on
# a Mac (colima) with no Linux machine:
#
#   at-spi2-core     accessibility bus launcher and registry
#   python3-pyatspi  libatspi client (atspi-client.py)
#   orca             the screen reader itself, read through its debug log
#   xvfb + openbox   an X server with a window manager, for focus events
#
# run.sh next to this file builds and starts it; do not run it by hand.
FROM debian:trixie-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates dbus dbus-user-session dbus-x11 procps \
      at-spi2-core gir1.2-atspi-2.0 python3 python3-pyatspi python3-gi \
      orca speech-dispatcher speech-dispatcher-espeak-ng \
      xvfb xauth openbox xdotool x11-utils \
      libegl1 libegl-mesa0 libgl1 libgl1-mesa-dri \
      libxkbcommon0 xkb-data fonts-dejavu-core \
    && rm -rf /var/lib/apt/lists/*

RUN useradd --create-home --uid 1000 tester
USER tester
ENV XDG_RUNTIME_DIR=/tmp/xdg LIBGL_ALWAYS_SOFTWARE=1 GALLIUM_DRIVER=llvmpipe
