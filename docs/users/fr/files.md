# Fichiers

L'adresse d'Altana ouvre la liste des fichiers. **Ouvrir le navigateur** ouvre le navigateur distant dans un autre onglet, et **Se déconnecter** ferme la session. La langue suit celle de votre navigateur, et Altana retient un autre choix sur cet appareil.

La première liste contient les téléchargements du navigateur distant, et la seconde les fichiers que vous lui avez [envoyés](browser.md). Le fichier le plus récent est en premier, et les listes se mettent à jour seules.

| État | Signification |
| --- | --- |
| En cours | Le navigateur distant télécharge encore le fichier, ou attend votre confirmation |
| Disponible | Le fichier est complet. Vous pouvez le télécharger. |
| Transfert en cours | Le fichier est en route vers un ordinateur. Il n'est pas supprimé pendant ce temps. |
| Transféré | Le fichier a été envoyé en entier. Il est bientôt supprimé. |

## Télécharger un fichier

Cliquez sur **Télécharger**. Votre propre navigateur enregistre le fichier, et peut reprendre un transfert interrompu.

Un fichier est supprimé 10 minutes après son transfert complet, et dans tous les cas 5 heures après la fin de son téléchargement. La liste affiche le temps restant. En cas de problème, transférez de nouveau le fichier pendant ce temps : les 10 minutes recommencent alors. Le serveur sait qu'il a tout envoyé, mais pas que votre ordinateur l'a enregistré. Vérifiez le fichier avant la fin du délai.

Les [paramètres](settings.md#fichiers) modifient ces durées.

## Supprimer un fichier

Cliquez sur **Supprimer**, puis confirmez. Le fichier est immédiatement retiré du serveur, et ne peut pas être récupéré. Les copies sur votre ordinateur ne sont pas touchées.

## Un fichier a été refusé

Un message en haut de la page indique la limite atteinte : la taille d'un fichier, celle de tous les fichiers, ou l'espace libre du serveur. Le fichier a été supprimé. Chromium ne le remarque pas tout de suite, et n'annonce un échec qu'à la fin du téléchargement : annulez-le dans Chromium. Supprimez des fichiers pour faire de la place, ou demandez à l'administrateur de changer les [limites](settings.md#fichiers). Le message disparaît après une heure, ou quand vous le fermez.

## Session

La liste compte comme une utilisation de la session tant que son onglet est visible.
