// Every text of the interface. A function receives the values that the text contains.
export const texts = {
  fr: {
    openBrowser: "Ouvrir le navigateur",
    language: "Langue",
    logout: "Se déconnecter",
    downloads: "Téléchargements",
    uploads: "Fichiers envoyés au navigateur",
    rules: (duration) =>
      `Un fichier est supprimé du serveur ${duration} après son transfert complet vers votre ordinateur. ` +
      "Pendant ce temps, vous pouvez le transférer de nouveau. Vérifiez que vous l'avez bien reçu : " +
      "le serveur sait ce qu'il a envoyé, mais pas ce que votre ordinateur a enregistré.",
    rulesKept: "Un fichier reste sur le serveur jusqu'à son échéance, même après son transfert.",
    uploadRules:
      "Pour envoyer un fichier, ouvrez la barre à gauche du navigateur distant, puis « Fichiers ». " +
      "Vous pouvez ensuite le choisir sur un site, dans le dossier « uploads ».",
    noDownload: "Aucun fichier. Les téléchargements du navigateur distant apparaissent ici.",
    noUpload: "Aucun fichier.",
    size: "Taille",
    date: "Date",
    expiry: "Suppression",
    left: "Temps restant",
    download: "Télécharger",
    downloadFile: (name) => `Télécharger ${name}`,
    delete: "Supprimer",
    deleteFile: (name) => `Supprimer ${name}`,
    cancel: "Annuler",
    question: (name) => `Supprimer « ${name} » du serveur ?`,
    states: {
      incomplete: "En cours",
      available: "Disponible",
      transferring: "Transfert en cours",
      transferred: "Transféré",
    },
    soon: "Suppression imminente",
    afterTransfer: "Après le transfert",
    unreachable: "Le serveur ne répond pas. Nouvel essai en cours…",
    notDeleted: (name) => `« ${name} » n'a pas pu être supprimé. Réessayez.`,
    dismiss: "Fermer",
    notices: {
      fileSize: (name, limit) => `${name} a été refusé : un fichier ne peut pas dépasser ${limit}.`,
      totalSize: (name, limit) =>
        `${name} a été refusé : les fichiers ne peuvent pas dépasser ${limit} en tout. Supprimez-en.`,
      freeSpace: (name, limit) =>
        `${name} a été refusé : le disque du serveur doit garder ${limit} libres. Supprimez des fichiers.`,
    },
    quoted: (name) => `« ${name} »`,
    unnamed: "Un téléchargement",
    units: ["o", "Ko", "Mo", "Go", "To"],
  },
  en: {
    openBrowser: "Open the browser",
    language: "Language",
    logout: "Log out",
    downloads: "Downloads",
    uploads: "Files sent to the browser",
    rules: (duration) =>
      `A file is deleted from the server ${duration} after its complete transfer to your computer. ` +
      "Until then, you can transfer it again. Check that you received it: " +
      "the server knows what it sent, but not what your computer saved.",
    rulesKept: "A file stays on the server until its expiry, even after its transfer.",
    uploadRules:
      "To send a file, open the bar on the left of the remote browser, then “Files”. " +
      "You can then select it on a website, in the “uploads” folder.",
    noDownload: "No file. The downloads of the remote browser appear here.",
    noUpload: "No file.",
    size: "Size",
    date: "Date",
    expiry: "Deletion",
    left: "Time left",
    download: "Download",
    downloadFile: (name) => `Download ${name}`,
    delete: "Delete",
    deleteFile: (name) => `Delete ${name}`,
    cancel: "Cancel",
    question: (name) => `Delete “${name}” from the server?`,
    states: {
      incomplete: "In progress",
      available: "Available",
      transferring: "Being transferred",
      transferred: "Transferred",
    },
    soon: "About to be deleted",
    afterTransfer: "After the transfer",
    unreachable: "The server does not answer. Trying again…",
    notDeleted: (name) => `“${name}” could not be deleted. Try again.`,
    dismiss: "Close",
    notices: {
      fileSize: (name, limit) => `${name} was refused: a file cannot be larger than ${limit}.`,
      totalSize: (name, limit) =>
        `${name} was refused: all files together cannot be larger than ${limit}. Delete some of them.`,
      freeSpace: (name, limit) =>
        `${name} was refused: ${limit} must remain free on the disk of the server. Delete some files.`,
    },
    quoted: (name) => `“${name}”`,
    unnamed: "A download",
    units: ["B", "KB", "MB", "GB", "TB"],
  },
};
