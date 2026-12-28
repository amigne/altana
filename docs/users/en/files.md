# Files

The address of Altana opens the list of files. **Open the browser** opens the remote browser in another tab, and **Log out** closes the session. The language follows your browser, and Altana remembers another choice on this device.

The first list contains the downloads of the remote browser, and the second one the files that you [sent to it](browser.md). The most recent file comes first, and the lists update themselves.

| State | Meaning |
| --- | --- |
| In progress | The remote browser is still downloading the file, or waits for your confirmation |
| Available | The file is complete. You can download it. |
| Being transferred | The file is on its way to a computer. It is not deleted during this time. |
| Transferred | The file was sent completely. It is deleted soon. |

## Download a file

Click **Download**. Your own browser saves the file, and can resume an interrupted transfer.

A file is deleted 10 minutes after its complete transfer, and 5 hours after the end of its download in any case. The list shows the time left. Transfer the file again during this time if something went wrong: the 10 minutes then start again. The server knows that it sent everything, but not that your computer saved it. Check the file before the time is over.

The [settings](settings.md#files) change these times.

## Delete a file

Click **Delete**, then confirm. The file is removed from the server immediately, and cannot be recovered. Copies on your computer are not affected.

## A file was refused

A message at the top of the page says which limit was reached: the size of one file, the size of all files, or the free space of the server. The file was removed. Chromium does not notice this immediately, and reports a failure only at the end of the download: cancel it there. Delete files to make room, or ask the administrator to change the [limits](settings.md#files). The message disappears after one hour, or when you close it.

## Session

The list counts as use of the session while its tab is visible.
