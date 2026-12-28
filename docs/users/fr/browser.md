# Utiliser le navigateur distant

Le navigateur distant est un Chromium ordinaire. Quelques points le distinguent d'un navigateur installé sur votre ordinateur.

- Les favoris, les paramètres, les cookies et les sessions des sites sont conservés quand le serveur redémarre et quand Altana est mis à jour. Les onglets qui étaient ouverts sont rouverts.
- Si vous fermez la dernière fenêtre, une nouvelle s'ouvre.
- Les téléchargements sont enregistrés sur le serveur, dans le répertoire `/downloads`. Ce répertoire ne peut pas être changé. Chaque fichier est supprimé 5 heures après la fin de son téléchargement, ou après la durée indiquée dans les [paramètres](settings.md#fichiers).
- Quand un site propose un téléchargement sans HTTPS, Chromium retient le fichier jusqu'à ce que vous le confirmiez dans sa liste des téléchargements. D'ici là, le fichier compte comme incomplet.
- Les adresses qui commencent par `file://` sont bloquées. Pour envoyer un fichier à un site, utilisez le bouton du site lui-même.
- Seuls les sites publics, sur les ports habituels, sont accessibles. Votre réseau domestique, le serveur et ses autres applications ne le sont pas.
- Il n'y a pas de terminal, et aucune autre application ne peut être lancée ni installée. Les extensions du navigateur peuvent être installées.
- Les appels audio et vidéo (Meet, Teams et services semblables) ne devraient pas fonctionner.
