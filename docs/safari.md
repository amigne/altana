# Manual test in Safari

Safari cannot be tested automatically (BR-7). Before a release, do these checks with the current version on macOS, on a test instance. Write the result, the version of Safari and the date in the issue of the release.

| No. | Check | Expected |
| --- | --- | --- |
| 1 | Open the address, log in with a password and a one-time code | The list of files appears |
| 2 | Log out, then log in with a passkey | The list of files appears |
| 3 | Open the browser | The remote browser appears and fills the window |
| 4 | Change the size of the window | The remote browser follows |
| 5 | Press Ctrl+Shift+F, then Escape | Full screen starts and ends |
| 6 | Write a text with accents in a page | The text is right |
| 7 | Copy a text on the Mac, paste it in the remote browser (Command+V) | The text arrives, perhaps after a click on **Paste** |
| 8 | Copy a text in the remote browser (Command+C), paste it in an application of the Mac | The text arrives |
| 9 | Do checks 7 and 8 with an image | Write down what works; the user documentation says "not guaranteed" |
| 10 | Play a video with sound, after a click | Picture and sound are fluid |
| 11 | Send a file with the bar on the left, then select it in a website | The website receives it |
| 12 | Download a file in the remote browser, then transfer it from the list | The file is complete, and its state is "Transferred" |
| 13 | Interrupt a transfer of a large file, then resume it | The file is complete |
| 14 | Log out in one tab while another shows the remote browser | The remote browser closes within a minute |
