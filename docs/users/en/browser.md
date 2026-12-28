# Use the remote browser

The remote browser is an ordinary Chromium. A few points differ from a browser on your own computer.

- Bookmarks, settings, cookies and website sessions are kept when the server restarts and when Altana is updated. The tabs that were open are opened again.
- If you close the last window, a new one opens.
- Downloads are saved on the server, in the directory `/downloads`. This directory cannot be changed.
- Addresses that begin with `file://` are blocked. To send a file to a website, use the website's own button.
- Only public websites on the usual ports can be reached. Your home network, the server and its other applications cannot.
- There is no terminal, and no other application can be started or installed. Browser extensions can be installed.
- Audio and video calls (Meet, Teams and similar) are not expected to work.
