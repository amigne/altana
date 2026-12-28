# Tutoriel

Ce tutoriel va de la première connexion à vos premiers fichiers. Il vous faut l'adresse d'Altana, un nom d'utilisateur et un mot de passe : l'administrateur les [crée](login.md#créer-lutilisateur). Il vous faut aussi une application d'authentification sur votre téléphone, par exemple Google Authenticator ou Aegis.

## 1. Se connecter pour la première fois

Ouvrez l'adresse d'Altana dans votre navigateur. Saisissez le nom d'utilisateur et le mot de passe, puis cliquez sur **Se connecter**.

![La page de connexion, avec un nom d'utilisateur et un mot de passe](../images/fr-login.png)

Altana demande maintenant un second facteur, et vous n'en avez pas encore. Cliquez sur **Enregistrer l'appareil**.

![La page qui demande un second facteur, avec le lien « Enregistrer l'appareil »](../images/fr-register.png)

Sous **Mot de passe à usage unique**, cliquez sur **Ajouter**. Altana vérifie avec un code qu'il s'agit bien de vous. L'administrateur lit ce code sur le serveur avec `./altana messages`, sauf si Altana envoie des e-mails. Saisissez-le, puis cliquez sur **Vérifier**.

![La boîte de dialogue qui demande le code du message](../images/fr-identity.png)

Cliquez sur **Suivant**. Scannez l'image avec l'application d'authentification, puis cliquez sur **Suivant** et saisissez les six chiffres que l'application affiche.

![La boîte de dialogue avec l'image à scanner](../images/fr-authenticator.png)

Ouvrez de nouveau l'adresse d'Altana, et saisissez les six chiffres que l'application affiche maintenant. Chaque code fonctionne une seule fois : s'il est refusé, attendez le suivant. Désormais, chaque connexion demande le mot de passe, puis ce code.

![La page qui demande six chiffres](../images/fr-code.png)

## 2. Ouvrir le navigateur distant

Vous voyez la liste des fichiers, encore vide. Cliquez sur **Ouvrir le navigateur**.

![La liste des fichiers, avec le bouton « Ouvrir le navigateur »](../images/fr-empty.png)

Le navigateur distant s'ouvre dans un nouvel onglet et le remplit. Utilisez-le comme n'importe quel navigateur : ouvrez des onglets, connectez-vous à des sites, copiez et collez. Les sites s'exécutent sur le serveur, et non sur votre ordinateur.

![Un site dans le navigateur distant](../images/fr-browser.png)

## 3. Recevoir un fichier

Téléchargez un fichier depuis un site, comme d'habitude. Il arrive sur le serveur, et pas encore sur votre ordinateur.

![Un téléchargement dans le navigateur distant](../images/fr-download.png)

Revenez à l'onglet d'Altana. Quand le fichier est **Disponible**, cliquez sur **Télécharger**. Votre propre navigateur l'enregistre.

![La liste avec un fichier disponible](../images/fr-files.png)

Le fichier est maintenant **Transféré**. Ouvrez-le sur votre ordinateur pour le vérifier. Le serveur le supprime après 10 minutes. En cas de problème, téléchargez-le de nouveau avant ce délai.

![La liste avec un fichier transféré et le temps restant](../images/fr-transferred.png)

## 4. Envoyer un fichier à un site

Dans le navigateur distant, cliquez sur le petit trait du bord gauche. Une barre s'ouvre. Cliquez sur **Fichiers**, puis sur **Téléverser des fichiers**, et choisissez le fichier sur votre ordinateur.

![La barre du navigateur distant, avec le bouton « Téléverser des fichiers »](../images/fr-bar.png)

Fermez la barre avec le même trait. Sur le site, cliquez sur le bouton qui sélectionne un fichier. Dans la boîte de dialogue, cliquez sur **uploads** à gauche, puis sur le fichier, puis sur **Ouvrir**. Ne double-cliquez pas sur le fichier : cela ferme la boîte de dialogue sans le sélectionner.

![La boîte de dialogue avec le dossier « uploads » et le fichier](../images/fr-select.png)

## 5. Se déconnecter

Dans la liste des fichiers, cliquez sur **Se déconnecter**. Le navigateur distant se ferme pour vous, mais garde ses onglets et les sites où vous êtes connecté. Vous les retrouvez à la prochaine connexion.

## Continuer

- [Connexion](login.md) : clés de sécurité, clés d'accès et perte du second facteur
- [Utiliser le navigateur distant](browser.md) : presse-papiers, son et plein écran
- [Fichiers](files.md) : durées, limites et suppression
- [Limites connues](limitations.md)
