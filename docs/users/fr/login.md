# Connexion

Altana demande un mot de passe et un second facteur. Rien n'est accessible sans les deux.

## Créer l'utilisateur

L'administrateur le fait sur le serveur, dans le répertoire `src`, après l'[installation](administration.md) :

```sh
./altana user alice alice@example.com
```

La commande affiche un mot de passe aléatoire, une seule fois. Relancez-la pour donner un nouveau mot de passe à l'utilisateur. Ses autres sessions restent ouvertes jusqu'à leur fin.

## Première connexion

1. Ouvrez l'adresse d'Altana, puis saisissez le nom et le mot de passe.
2. Cliquez sur **Enregistrer l'appareil**. Pour s'assurer qu'il s'agit bien de vous, Altana demande un code. Par défaut, ce code n'est pas envoyé par e-mail : `./altana messages` l'affiche sur le serveur.
3. Ajoutez un second facteur. Ajoutez aussi l'autre plus tard, ce qui est prudent si vous en perdez un.
   - **Mot de passe à usage unique** : scannez l'image avec une application d'authentification sur votre téléphone, puis saisissez son code.
   - **Identifiants WebAuthn** : utilisez une clé de sécurité, ou une clé d'accès (passkey) de votre ordinateur ou de votre téléphone.
4. Ouvrez de nouveau l'adresse d'Altana, et connectez-vous avec le second facteur.

Vous pouvez changer votre mot de passe et vos seconds facteurs sur la même page, à l'adresse `/auth/settings`. Vous devez vous être connecté avec les deux facteurs, et Altana demande un code comme ci-dessus. Si vous oubliez le mot de passe, seul l'administrateur peut vous en donner un nouveau.

## Sessions

- Une session se termine dans tous les cas 12 heures après la connexion, et après 1 heure sans utilisation. Un navigateur distant ouvert compte comme une utilisation.
- Pour vous déconnecter, cliquez sur **Se déconnecter** dans la [liste des fichiers](files.md), ou ouvrez l'adresse `/auth/logout`. Toutes les fenêtres du navigateur distant qui utilisent cette session se ferment en moins d'une minute, y compris dans les autres onglets. Il en va de même à la fin des 12 heures.
- Après 3 échecs en 2 minutes, l'utilisateur et l'adresse sont bannis pendant 5 minutes. Le bon mot de passe est alors refusé lui aussi.
- Tous les visiteurs ensemble peuvent essayer 10 codes de second facteur de suite, puis 5 par minute.
- Un redémarrage d'Altana met fin à toutes les sessions.

Les [paramètres](settings.md) modifient ces valeurs.

## Si vous perdez votre second facteur

Sur le serveur, dans le répertoire `src`, supprimez l'application d'authentification, puis ajoutez-en une autre comme lors de la première connexion :

```sh
docker compose exec authelia authelia storage user totp delete alice
```

Pour les clés de sécurité, utilisez `docker compose exec authelia authelia storage user webauthn delete alice --all`.
