# The remote browser. The upstream image provides Chromium and Selkies; only what they need at run time is kept.
FROM linuxserver/chromium:3444baf2-ls70@sha256:0f5eaa917f8fbe5cfbf828f7e3951668babf4d9995aa851020d9cbeda31e8bfb AS upstream
SHELL ["/bin/bash", "-o", "pipefail", "-c"]

# Terminals, sudo, compilers, package managers, network tools and firmware are removed (SE-3), and with them most of
# the known vulnerabilities of the image. The second command removes packages that nothing uses at run time, although
# others declare a dependency on them. No package can be installed afterwards.
RUN apt-mark showmanual | xargs apt-mark auto >/dev/null \
  && apt-mark manual bash ca-certificates chromium chromium-l10n fonts-noto-cjk fonts-noto-color-emoji fonts-noto-core \
    libegl-mesa0 libegl1 libgbm1 libgl1-mesa-dri libgles2 libxkbcommon0 locales tzdata xkb-data >/dev/null \
  && SUDO_FORCE_REMOVE=yes DEBIAN_FRONTEND=noninteractive apt-get autoremove --purge --yes --allow-remove-essential \
    --option APT::AutoRemove::RecommendsImportant=false --option APT::AutoRemove::SuggestsImportant=false \
  && rm -f /var/lib/dpkg/info/*.prerm /var/lib/dpkg/info/*.postrm \
  && dpkg --purge --force-depends --force-remove-essential --force-remove-protected adduser apt apt-utils \
    firmware-amd-graphics firmware-linux-nonfree firmware-misc-nonfree libapt-pkg7.0 login mount openssl \
    openssl-provider-legacy passwd perl-base sqv tar util-linux x11-utils xdg-utils \
  && rm -rf /etc/chromium /etc/chromium.d /etc/cont-init.d /etc/s6-overlay /etc/services.d /usr/share/doc /usr/share/man \
    /var/cache/* /var/lib/apt /var/log/* \
  && find /etc /opt /usr /var -type f -perm /6000 -exec chmod a-s {} + \
  && mkdir /base && cp --no-dereference /bin /lib /lib64 /sbin /base/ \
  && install --directory --mode 1777 /base/tmp \
  && install --directory --owner 1000 --group 1000 --mode 700 /base/config /base/downloads /base/uploads

# Only what is copied here is kept. Files removed above would remain in the layers of the upstream image.
FROM scratch
COPY --from=upstream /base /
COPY --from=upstream /usr /usr
COPY --from=upstream /etc /etc
COPY --from=upstream /opt /opt
COPY --from=upstream /var /var
COPY files/ /
USER 1000:1000

# The base is empty and defines no PATH.
ENV PATH=/usr/local/bin:/usr/bin:/usr/sbin
# Chromium takes its language from LANGUAGE, but only if LANG is set.
ENV LANG=en_US.UTF-8 LANGUAGE=fr
ENV HOME=/config XDG_RUNTIME_DIR=/run/altana PIXELFLUX_WAYLAND=true SELKIES_QUARANTINE_XDG=off

# Chromium is the only application of the desktop: the window manager has no menu and no shortcut that starts another.
ENV SELKIES_WM=true SELKIES_WAYLAND_SOCKET_INDEX=0 SELKIES_WM_KEYBINDS=false SELKIES_WM_MENUS=false \
  SELKIES_SESSION_SWITCH=false SELKIES_COMMAND_ENABLED=false SELKIES_ENABLE_SHARING=false

# Files are sent through Selkies but never received (ADR 0004).
ENV SELKIES_FILE_TRANSFERS=upload SELKIES_FILE_MANAGER_PATH=/uploads SELKIES_FILE_DIALOGS=false \
  SELKIES_PRINTING_ENABLED=false

# Calls do not work through the outbound proxy, so nothing asks for the microphone or the camera of the user.
ENV SELKIES_MICROPHONE_ENABLED=false|locked SELKIES_WEBCAM_ENABLED=false|locked SELKIES_GAMEPAD_ENABLED=false|locked \
  SELKIES_SECOND_SCREEN=false|locked
# WebRTC needs a connection that does not pass through the gateway.
ENV SELKIES_MODE=websockets SELKIES_ENABLE_DUAL_MODE=false

ENV SELKIES_UI_TITLE=Altana SELKIES_UI_SHOW_LOGO=false SELKIES_UI_SIDEBAR_SHOW_GAMEPADS=false \
  SELKIES_UI_SIDEBAR_SHOW_WEBCAM=false SELKIES_UI_SIDEBAR_SHOW_APPS=false SELKIES_UI_SIDEBAR_SHOW_SHARING=false \
  SELKIES_UI_SIDEBAR_SHOW_GAMING_MODE=false

EXPOSE 3000
HEALTHCHECK --interval=10s --timeout=5s --start-period=60s --start-interval=1s CMD ["altana-browser", "health"]
CMD ["altana-browser", "session"]
