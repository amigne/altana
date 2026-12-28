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

## Copy and paste

Copy and paste with the usual shortcuts, in both directions. Text and images work.

| Local browser | Text | Images | Remark |
| --- | --- | --- | --- |
| Chrome, Edge | yes | yes | The first time, the browser asks whether Altana may use the clipboard. Allow it. |
| Firefox | yes | yes | Firefox may show a small **Paste** button at the mouse pointer. Click it, or press Ctrl+V again. |
| Safari | yes | not guaranteed | Like Firefox. Use the usual shortcuts with the Command key. |

If the browser refuses, open the bar on the left edge, then **Clipboard**. The field contains the text of the remote browser, and sends it what you write there. **Upload Image** sends a picture. In the same place, **Send to session** and **Receive from session** stop the exchange in one direction. Files are never copied through the clipboard.

## Picture, sound and full screen

- The remote browser follows the size of your window. Ctrl+Shift+F shows it in full screen, and Escape leaves it.
- Sound starts after your first click or key press: browsers do not allow it before.
- The bar on the left contains the quality of the picture (**Video Settings**) and of the sound (**Audio Settings**). The [settings](settings.md#picture-and-sound) give the values at the beginning.
- The remote browser cannot use your microphone, camera or game controller.
