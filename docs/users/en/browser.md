# Use the remote browser

The remote browser is an ordinary Chromium. A few points differ from a browser on your own computer.

- Bookmarks, settings, cookies and website sessions are kept when the server restarts and when Altana is updated. The tabs that were open are opened again.
- If you close the last window, a new one opens.
- Downloads are saved on the server, in the directory `/downloads`. This directory cannot be changed. Each file is deleted 5 hours after the end of its download, or after the time in the [settings](settings.md#files).
- When a website offers a download without HTTPS, Chromium keeps the file until you confirm it in its list of downloads. Until then, the file counts as incomplete.
- To send a file to a website, first send it to the remote browser:
  1. Open the bar on the left edge of the window, then **Files**, and click **Upload Files**. You can also drop files on the window.
  2. On the website, click the button that selects a file. In the dialog that opens, click **uploads** on the left, then the file, then **Open**. A double click closes the dialog without selecting the file.

  The file is deleted 5 hours after it arrived, or after the time in the settings. Files never leave the remote browser through this bar.
- Addresses that begin with `file://` are blocked. To send a file to a website, use the website's own button.
- Only public websites on the usual ports can be reached. Your home network, the server and its other applications cannot.
- There is no terminal, and no other application can be started or installed. Browser extensions can be installed.
- Audio and video calls (Meet, Teams and similar) are not expected to work.
