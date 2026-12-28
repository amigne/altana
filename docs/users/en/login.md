# Login

Altana asks for a password and for a second factor. Nothing is reachable without both.

## Create the user

The administrator does this on the server, in the directory `src`, after the [installation](administration.md):

```sh
./altana user alice alice@example.com
```

The command shows a random password, once. Run it again to give the user a new password. The other sessions of the user stay open until they end.

## First login

1. Open the address of Altana, and enter the name and the password.
2. Click **Register device**. To make sure that it is you, Altana asks for a code. By default this code is not sent by e-mail: `./altana messages` shows it on the server.
3. Add a second factor. Add the other one later too, which is wise if you lose one.
   - **One-Time Password**: scan the picture with an authenticator application on your phone, then enter its code.
   - **WebAuthn Credentials**: use a security key, or a passkey of your computer or phone.
4. Open the address of Altana again, and log in with the second factor.

You can change your password and your second factors on the same page, at the address `/auth/settings`. You must have logged in with both factors, and Altana asks for a code as above. If you forget the password, only the administrator can give you a new one.

## Sessions

- A session ends 12 hours after the login in any case, and after 1 hour without use. An open remote browser counts as use.
- To log out, click **Log out** in the [list of files](files.md), or open the address `/auth/logout`. All windows of the remote browser that use this session close within a minute, also those in other tabs. The same happens at the end of the 12 hours.
- After 3 failures within 2 minutes, the user and the address are banned for 5 minutes. The right password is refused too during that time.
- All visitors together can try 10 codes of a second factor in a row, then 5 per minute.
- A restart of Altana ends all sessions.

The [settings](settings.md) change these values.

## If you lose your second factor

On the server, in the directory `src`, remove the authenticator application, then add another one as for the first login:

```sh
docker compose exec authelia authelia storage user totp delete alice
```

For security keys, use `docker compose exec authelia authelia storage user webauthn delete alice --all`.
