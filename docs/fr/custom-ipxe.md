# iPXE personnalisé avec HTTPS

Les bootloaders fournis restent inchangés. Le script de build facultatif utilise la révision `39a440d082a65a5b8e11e734cd6caf0991b70771` d'iPXE, avec HTTPS, les paramètres POST et les formulaires à mot de passe masqué activés pour BIOS et UEFI. C'est une voie de modernisation facultative, pour intégrer la confiance envers un certificat et profiter des correctifs récents d'iPXE, pas un prérequis pour la protection par mot de passe avec un chargeur signé officiel compatible.

En UEFI, `ipxe-legacy` est utilisé pour le démarrage réseau comme pour le démarrage USB. Il conserve les pilotes du firmware au lieu de prendre la main sur les contrôleurs USB. Les pilotes natifs des cartes réseau USB sont exclus. Teste ta carte réseau, ton clavier et le bootloader suivant avant de déployer ; la validation physique de la régression clavier signalée reste à faire.

## Construire et installer

Choisis le certificat public auquel faire confiance avant de construire. Préfère un certificat de CA stable dont la clé reste hors du serveur de démarrage. Le certificat serveur auto-signé d'un déploiement convient aussi, mais le remplacer oblige à reconstruire les chargeurs.

```sh
CONTAINER_ENGINE=podman bash scripts/build-modern-bootloaders.sh /tmp/bootimus-modern /path/to/ca.pem
```

Le script a besoin de Bash, d'OpenSSL, de `sha256sum` et de Docker ou Podman. Il refuse un répertoire de sortie existant. Il intègre les certificats publics et leurs empreintes de confiance, jamais de clés privées. Vérifie `SHA256SUMS` avant de copier la sortie vers `<data>/bootloaders/modern/`. Sélectionne d'abord `modern` pour un client de test. Utilise son `bootimus.usb` pour les tests USB ; le téléchargement USB fourni par l'interface d'administration reste l'ancien chargeur.

Le build conserve le correctif des requêtes HTTP par plage utilisé pour les grandes images. La version de mtools et la révision d'iPXE sont figées ; aucun patch expérimental de TLS ou d'encodage des mots de passe n'est nécessaire.

## Changements de certificat

Configure le certificat et la clé HTTPS d'administration de Bootimus comme décrit dans le [guide de déploiement](deployment.md). Le certificat doit couvrir l'adresse du serveur utilisée par les clients au démarrage. Sers les éventuels certificats intermédiaires avec le certificat final. Intégrer la racine de confiance évite de dépendre d'un service externe de téléchargement de certificats. Cela suit la [configuration des certificats d'iPXE](https://ipxe.org/crypto).

Renouveler un certificat final sous la même CA de confiance ne demande pas de nouveaux chargeurs. Pour une rotation de CA, passe à la fois l'ancien et le nouveau certificat public de CA au script de build, distribue ces chargeurs, puis change le certificat du serveur. Reconstruis sans l'ancienne CA après la migration. Applique la même procédure de recouvrement pour la rotation de certificats auto-signés épinglés. Ne désactive jamais la vérification des certificats et n'active pas de chiffrements serveur obsolètes pour faire fonctionner un ancien chargeur.

## Secure Boot et périmètre

Rien de ce que produit le script de build n'est signé. Les déploiements qui gèrent leurs propres clés de signature peuvent choisir les cibles Secure Boot restreintes d'iPXE :

```sh
IPXE_SECURE_BOOT=1 CONTAINER_ENGINE=podman bash scripts/build-modern-bootloaders.sh /tmp/bootimus-secure /path/to/ca.pem
```

Cela produit un jeu `modern-secureboot`. Signe ses exécutables UEFI hors du conteneur avec la clé de signature de ton déploiement, puis enrôle le certificat de signature public en suivant la procédure documentée de ton firmware. Par exemple, avec `sbsigntool` :

```sh
sbsign --key /path/to/signing.key --cert /path/to/signing.pem --output /tmp/bootimus-secure/bootimus-signed.efi /tmp/bootimus-secure/bootimus.efi
sbverify --cert /path/to/signing.pem /tmp/bootimus-secure/bootimus-signed.efi
```

Déploie les copies signées sous les noms de fichiers indiqués dans `manifest.json` et régénère `SHA256SUMS` après la signature. Signer un fichier EFI autonome ne met pas à jour la copie contenue dans `bootimus.usb` ; cette image USB reste non signée. Ne signe pas le build ordinaire, non restreint, en guise de substitut. Teste le shim, le bootloader et le noyau qui suivent avec Secure Boot appliqué, y compris le rejet des exécutables non signés. Voir le [guide Secure Boot d'iPXE](https://ipxe.org/secboot).

Garde `secureboot-official` inchangé. Une signature personnalisée ne confère pas la confiance de Microsoft. L'iPXE officiel signé v2.0.0 envoie les caractères `+` littéraux sans les échapper dans les formulaires. La fonction de mot de passe de Bootimus refuse `+` et les espaces ASCII pour éviter les correspondances ambiguës, et refuse `;` parce qu'iPXE ne l'échappe pas et que l'analyseur de formulaires de Go le rejette. Le chargeur signé inchangé peut donc être utilisé avec un HTTPS de confiance. La révision plus récente figée corrige l'encodage du plus, mais Bootimus garde la restriction tant qu'il prend en charge les anciens chargeurs. La compatibilité des claviers UEFI physiques reste non vérifiée.

La confiance envers les certificats HTTPS et la confiance de signature Secure Boot sont distinctes. Le script intégré découvre toujours Bootimus par DHCP et récupère son bootstrap par TFTP/HTTP : cette configuration suppose donc un réseau de provisionnement de confiance. Elle n'authentifie pas ce bootstrap et ne protège pas les téléchargements d'images. Un chargeur qui ne peut pas mener à bien l'authentification par mot de passe doit s'arrêter au menu ou à l'image protégés, et non se rabattre sur un démarrage non protégé.
