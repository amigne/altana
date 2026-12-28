# Utiliser le navigateur distant

Le navigateur distant est un Chromium ordinaire. Quelques points le distinguent d'un navigateur installé sur votre ordinateur.

- Les favoris, les paramètres, les cookies et les sessions des sites sont conservés quand le serveur redémarre et quand Altana est mis à jour. Les onglets qui étaient ouverts sont rouverts.
- Si vous fermez la dernière fenêtre, une nouvelle s'ouvre.
- Les téléchargements sont enregistrés sur le serveur, dans le répertoire `/downloads`. Ce répertoire ne peut pas être changé. Chaque fichier est supprimé 5 heures après la fin de son téléchargement, ou après la durée indiquée dans les [paramètres](settings.md#fichiers).
- Quand un site propose un téléchargement sans HTTPS, Chromium retient le fichier jusqu'à ce que vous le confirmiez dans sa liste des téléchargements. D'ici là, le fichier compte comme incomplet.
- Pour envoyer un fichier à un site, envoyez-le d'abord au navigateur distant :
  1. Ouvrez la barre sur le bord gauche de la fenêtre, puis **Fichiers**, et cliquez sur **Téléverser des fichiers**. Vous pouvez aussi déposer des fichiers sur la fenêtre.
  2. Sur le site, cliquez sur le bouton qui sélectionne un fichier. Dans la boîte de dialogue qui s'ouvre, cliquez sur **uploads** à gauche, puis sur le fichier, puis sur **Ouvrir**. Un double clic ferme la boîte de dialogue sans sélectionner le fichier.

  Le fichier est supprimé 5 heures après son arrivée, ou après la durée indiquée dans les paramètres. Aucun fichier ne sort du navigateur distant par cette barre.
- Les adresses qui commencent par `file://` sont bloquées. Pour envoyer un fichier à un site, utilisez le bouton du site lui-même.
- Seuls les sites publics, sur les ports habituels, sont accessibles. Votre réseau domestique, le serveur et ses autres applications ne le sont pas.
- Il n'y a pas de terminal, et aucune autre application ne peut être lancée ni installée. Les extensions du navigateur peuvent être installées.
- Les appels audio et vidéo (Meet, Teams et services semblables) ne devraient pas fonctionner.

## Copier et coller

Copiez et collez avec les raccourcis habituels, dans les deux sens. Le texte et les images fonctionnent.

| Navigateur local | Texte | Images | Remarque |
| --- | --- | --- | --- |
| Chrome, Edge | oui | oui | La première fois, le navigateur demande si Altana peut utiliser le presse-papiers. Acceptez. |
| Firefox | oui | oui | Firefox peut afficher un petit bouton **Coller** près du pointeur. Cliquez dessus, ou appuyez de nouveau sur Ctrl+V. |
| Safari | oui | non garanti | Comme Firefox. Utilisez les raccourcis habituels avec la touche Commande. |

Si le navigateur refuse, ouvrez la barre à gauche, puis **Presse-papiers**. Le champ contient le texte du navigateur distant, et lui envoie ce que vous y écrivez. **Téléverser une image** envoie une image. Au même endroit, **Envoyer vers la session** et **Recevoir de la session** arrêtent l'échange dans un sens. Les fichiers ne passent jamais par le presse-papiers.

## Image, son et plein écran

- Le navigateur distant suit la taille de votre fenêtre. Ctrl+Maj+F l'affiche en plein écran, et Échap le quitte.
- Le son commence après votre premier clic ou votre première touche : les navigateurs ne l'autorisent pas avant.
- La barre à gauche contient la qualité de l'image (**Paramètres vidéo**) et du son (**Paramètres audio**). Les [paramètres](settings.md#image-et-son) donnent les valeurs de départ.
- Le navigateur distant ne peut pas utiliser votre microphone, votre caméra ni votre manette de jeu.
