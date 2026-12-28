# Tutorial

This tutorial goes from the first login to your first files. You need the address of Altana, a user name and a password: the administrator [creates them](login.md#create-the-user). You also need an authenticator application on your phone, for example Google Authenticator or Aegis.

## 1. Log in for the first time

Open the address of Altana in your browser. Enter the user name and the password, then click **Sign in**.

![The login page, with a user name and a password](../images/en-login.png)

Altana now wants a second factor, and you have none yet. Click **Register device**.

![The page that asks for a second factor, with the link "Register device"](../images/en-register.png)

Under **One-Time Password**, click **Add**. Altana checks that it is you with a code. The administrator reads this code on the server with `./altana messages`, unless Altana sends e-mails. Enter it, then click **Verify**.

![The dialog that asks for the code of the message](../images/en-identity.png)

Click **Next**. Scan the picture with the authenticator application, then click **Next** and enter the six digits that the application shows.

![The dialog with the picture to scan](../images/en-authenticator.png)

Open the address of Altana again, and enter the six digits that the application shows now. Each code works once: if it is refused, wait for the next one. From now on, each login asks for the password, then for this code.

![The page that asks for six digits](../images/en-code.png)

## 2. Open the remote browser

You see the list of files, which is still empty. Click **Open the browser**.

![The list of files, with the button "Open the browser"](../images/en-empty.png)

The remote browser opens in a new tab and fills it. Use it like any browser: open tabs, log in to websites, copy and paste. The websites run on the server, and not on your computer.

![A website in the remote browser](../images/en-browser.png)

## 3. Receive a file

Download a file from a website, as usual. It arrives on the server, and not yet on your computer.

![A download in the remote browser](../images/en-download.png)

Go back to the tab of Altana. When the file is **Available**, click **Download**. Your own browser saves it.

![The list with an available file](../images/en-files.png)

The file is now **Transferred**. Open it on your computer to check it. The server deletes it after 10 minutes. If something went wrong, download it again before that.

![The list with a transferred file and the time that is left](../images/en-transferred.png)

## 4. Send a file to a website

In the remote browser, click the small line on the left edge. A bar opens. Click **Files**, then **Upload Files**, and select the file on your computer.

![The bar of the remote browser, with the button "Upload Files"](../images/en-bar.png)

Close the bar with the same line. On the website, click the button that selects a file. In the dialog, click **uploads** on the left, then the file, then **Open**. Do not double-click the file: this closes the dialog without selecting it.

![The dialog with the folder "uploads" and the file](../images/en-select.png)

## 5. Log out

In the list of files, click **Log out**. The remote browser closes for you, but keeps its tabs and the websites where you are logged in. You find them again after the next login.

## Continue

- [Login](login.md): security keys, passkeys and a lost second factor
- [Use the remote browser](browser.md): clipboard, sound and full screen
- [Files](files.md): times, limits and deletion
- [Known limitations](limitations.md)
