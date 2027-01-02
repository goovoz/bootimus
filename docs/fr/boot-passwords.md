# Mots de passe du menu de démarrage

La protection du menu ne protège pas les fichiers image eux-mêmes. Les téléchargements directs, les autres scripts de démarrage et les autres services de démarrage n'entrent pas dans son périmètre. Utilise un réseau de provisionnement de confiance : DHCP, TFTP et le bootstrap HTTP initial ne sont pas authentifiés par ces vérifications de mot de passe.

## Prérequis

Active HTTPS pour l'administration et utilise un build d'iPXE avec HTTPS, les paramètres POST et les formulaires à mot de passe masqué. Le chargeur doit faire confiance au certificat HTTPS et valider l'adresse du serveur. L'ancien jeu `default` n'a pas ces fonctions. Le jeu `secureboot-official` v2.0.0, inchangé, prend en charge la vérification des mots de passe avec la restriction de caractères ci-dessous ; un build personnalisé n'est pas nécessaire dans ce cas. Teste la prise en charge du clavier sur le matériel visé avant le déploiement.

Utilise une CA stable pour les renouvellements courants de certificat. Avant de changer de CA ou de certificat auto-signé épinglé, provisionne à la fois l'ancienne et la nouvelle confiance sur les clients, puis retire l'ancienne après la migration. Une reconstruction n'est nécessaire que lorsque la confiance est intégrée dans un chargeur personnalisé ; la confiance TLS provisionnée dans le firmware se met à jour séparément. Ne désactive pas la vérification TLS et n'affaiblis pas les réglages de chiffrement du serveur. Les requêtes de mot de passe vont directement à l'écouteur HTTPS d'administration ; la terminaison TLS sur un reverse proxy n'est pas prise en charge pour cet endpoint.

Le chargeur signé officiel conserve sa chaîne Secure Boot existante. La confiance HTTPS est distincte : elle peut s'appuyer sur la [confiance envers les CA publiques](https://ipxe.org/crypto) d'iPXE, ou sur une CA privée provisionnée dans la variable UEFI `TlsCaCertificate` du client lorsque c'est pris en charge. Le certificat doit couvrir l'adresse du serveur configurée. Provisionner la confiance TLS ne demande pas de changer les clés de signature Secure Boot du firmware. Les builds personnalisés restent une alternative pour les déploiements qui ont besoin d'une confiance intégrée ; pour Secure Boot, ces binaires doivent être signés par le déploiement.

La voie du chargeur signé a été testée dans QEMU avec la confiance de signature Microsoft d'origine et une CA jetable ajoutée uniquement à `TlsCaCertificate`. La compatibilité des claviers UEFI physiques et les autres méthodes de provisionnement de la confiance dans le firmware restent non vérifiées. Si un chargeur ne peut pas s'authentifier, le démarrage protégé échoue ; il ne se rabat jamais sur une image non protégée.

## Restriction temporaire sur les caractères

Les mots de passe global et d'image ne doivent contenir ni `+`, ni `;`, ni espace ASCII. iPXE v2.0.0 n'échappe pas les caractères `+` littéraux dans les envois de formulaire, le serveur les lit donc comme des espaces. Refuser les deux empêche qu'une faute de frappe `a+b` corresponde à `a b`. iPXE laisse aussi les points-virgules non échappés, ce que l'analyseur de formulaires de Go rejette. Les autres signes de ponctuation restent autorisés ; teste-les avec la disposition de clavier du client. La [correction amont de l'encodage du plus](https://github.com/ipxe/ipxe/commit/081d235ae2ec99e3ef2b8b7847ee1930896e77cf) ne corrige pas les points-virgules. Ces restrictions ne seront réexaminées qu'une fois des chargeurs compatibles disponibles et testés.

L'interface et l'API refusent les changements de mot de passe incompatibles sans modifier la protection existante. L'authentification refuse aussi ces caractères. Réinitialise tout mot de passe qui en contient et qui a été défini avec une version de développement antérieure ; les empreintes enregistrées ne permettent pas de savoir s'il faut le faire. Laisser le champ vide conserve l'empreinte existante, même incompatible. La suppression du mot de passe reste possible.

## Définir ou supprimer un mot de passe

Dans **Boot Menu**, définis le mot de passe global facultatif. Dans les propriétés d'une image, définis son mot de passe d'image, facultatif lui aussi. Les deux sont désactivés par défaut. Laisse un champ de mot de passe vide pour conserver la valeur actuelle ; coche la case de suppression (**Supprimer le mot de passe du menu de démarrage**, ou **Remove the image password** pour une image) pour désactiver la protection. Pour définir un mot de passe, il faut ouvrir l'interface d'administration en HTTPS.

- Un mot de passe global est demandé avant d'entrer dans le menu de démarrage réseau. Le démarrage local reste disponible sans lui.
- Un mot de passe d'image est demandé quand cette image est choisie. Sans mot de passe global, le menu reste consultable.
- Quand les deux sont configurés, déverrouiller le menu ne déverrouille pas l'image.
- Les images par défaut, les images de prochain démarrage et les choix issus d'un profil de déploiement passent par la même vérification d'image. Annuler ou échouer à l'authentification ne consomme pas un prochain démarrage protégé.
- Annuler ramène au menu. Un échec d'authentification ou TLS ne démarre jamais une image protégée. Une adresse source a droit à cinq essais de mot de passe par minute au maximum.

Les mots de passe sont stockés sous forme d'empreintes bcrypt et ne sont jamais renvoyés par les API de lecture ordinaires ni inclus dans les scripts de démarrage. Un endpoint de synchronisation HTTPS distinct, réservé aux administrateurs, fournit les vérificateurs aux réplicas. La longueur maximale est de 72 octets. Teste la ponctuation et ta disposition de clavier sur de vrais clients avant le déploiement.

Les requêtes d'authentification d'image utilisent un jeton de menu valable cinq minutes, limité à l'adresse MAC du client et à son adresse source. Changer le mot de passe global ou redémarrer le serveur l'invalide. Les adresses MAC ne sont pas des identités d'appareil. Utilise **Lock network-boot menu** pour quitter le menu ou t'authentifier de nouveau après expiration ; l'expiration ne masque pas un menu déjà affiché.

Les vérifications s'appliquent aux images ISO et au menu global de démarrage réseau. Il n'y a pas de mot de passe distinct pour les outils, les cibles SAN, les tâches d'imagerie disque ou les images de nœud Kubernetes ; le mot de passe global couvre l'accès à ces voies de démarrage, sauf pour une tâche d'imagerie disque que tu as déjà prévue pour un client et pour les [machines Kubernetes](kubernetes.md#avec-un-mot-de-passe-du-menu-de-démarrage) que tu as choisies.

## Tester un mot de passe sans client

L'émulateur de la page **Boot Menu** exécute le vrai menu d'un client, demandes de mot de passe comprises. Les administrateurs peuvent y saisir un mot de passe et voir le résultat qu'obtient un client, sans qu'un démarrage soit journalisé, qu'une action de prochain démarrage soit consommée ni que les essais d'un client soient comptés. Il ne peut pas te dire si le chargeur d'un client fait confiance au certificat, ni si son clavier saisit les caractères que tu attends. Voir [Prévisualiser le menu de boot d'un client](clients.md#prévisualiser-le-menu-de-boot-dun-client).

## Démarrage local depuis le menu verrouillé

Dans **Boot Menu**, active **Disque local par défaut dans le menu verrouillé** pour présélectionner le démarrage local avant l'authentification. Règle **Délai du menu verrouillé (secondes)** entre 1 et 86400 secondes pour un démarrage local automatique, ou sur 0 pour attendre indéfiniment. N'importe quelle touche arrête le compte à rebours ; revenir au menu verrouillé en lance un nouveau. Les deux réglages sont indépendants de l'entrée par défaut et du délai du menu déverrouillé. Les installations existantes gardent le comportement précédent tant que l'option n'est pas activée.

Une [image de prochain démarrage, une tâche d'imagerie disque ou une image de nœud](#prochain-démarrage-sur-le-menu-verrouillé) que tu as prévue pour un client démarre avant ce compte à rebours. Les profils de déploiement ne contournent pas le mot de passe et ne sont pas consommés par un démarrage local. En BIOS, le démarrage local essaie le disque `0x80` ; en UEFI, il revient à l'ordre de démarrage du firmware. Vérifie que le firmware a une entrée de disque local après le PXE pour éviter une boucle de démarrage réseau.

`PUT /api/theme` accepte aussi `locked_menu_local_boot` et `locked_menu_timeout`. Les champs omis conservent leur valeur actuelle. Les réplicas synchronisent ces deux réglages.

## Prochain démarrage sur le menu verrouillé

Quand tu prévois une image de prochain démarrage ou une tâche d'imagerie disque pour un client, elle démarre même si le menu est verrouillé : tu peux ainsi travailler sur une machine à distance sans que quelqu'un saisisse le mot de passe. Seule cette action s'exécute. Le reste du menu reste verrouillé, et une image de prochain démarrage est consommée comme d'habitude.

Il en va de même pour les machines que tu as choisies pour [Sidero Omni ou ajoutées à un cluster](kubernetes.md) : elles démarrent leur image de nœud pendant que le menu est verrouillé. Ensuite, elles reçoivent le menu verrouillé comme tous les autres clients. Pour les machines sans personne devant, utilise le [démarrage local depuis le menu verrouillé](#démarrage-local-depuis-le-menu-verrouillé) ou place le disque en premier dans l'ordre de démarrage du firmware.

Les éléments suivants attendent toujours que quelqu'un déverrouille le menu :

- Les images qui ont leur propre mot de passe, car une machine sans surveillance s'arrêterait à l'invite
- Les cibles SAN, car leur script de démarrage peut contenir des mots de passe de stockage

Bootimus reconnaît le client à son adresse MAC, qu'une autre machine du réseau pourrait copier. Si cela compte, définis un mot de passe d'image. Les images de nœud n'ont pas de mot de passe ; le [guide Kubernetes](kubernetes.md#garder-le-lien-secret) indique pendant combien de temps elles sont distribuées.

## Images sur le menu verrouillé

Dans **Images → Properties**, active **Show on locked boot menu** pour une image de borne ou toute autre image qui doit pouvoir être choisie avant le mot de passe global. L'option est désactivée par défaut et ne contourne que le mot de passe global du menu. Le mot de passe propre à une image s'applique toujours ; n'en définis pas pour un démarrage sans mot de passe. L'image doit aussi être activée et visible par ce client selon les règles existantes (publique, assignation, groupe ou profil).

Les exceptions apparaissent à côté du démarrage local dans le menu verrouillé. Elles ne déverrouillent jamais le shell, les outils ou les autres images, et n'exécutent pas automatiquement les actions d'un profil. Chaque choix revérifie les autorisations en cours. Annuler la demande de mot de passe d'une image ramène au menu verrouillé ; seul un choix abouti consomme l'action de prochain démarrage correspondante.

Les réplicas copient l'indicateur d'exception et révoquent une suppression observée même si la synchronisation des vérificateurs de mots de passe échoue. Mets à niveau les réplicas avant d'utiliser les exceptions. Cela reste une protection du menu sur un réseau de provisionnement de confiance, pas un contrôle d'accès aux téléchargements directs.

## API

`PUT /api/theme` et `PUT /api/images?filename=...` acceptent `boot_password`. Omets-le pour conserver le mot de passe, fournis une chaîne non vide pour le définir, ou `""` pour le supprimer. Les réponses contiennent `boot_password_required` et un `boot_password_revision` opaque, jamais le mot de passe ni son empreinte. La révision change à chaque définition ou suppression. Modifier directement l'un de ces deux champs d'état n'a aucun effet.

Les clients au démarrage envoient des corps POST encodés en URL à `/boot-auth` sur le port HTTPS d'administration. Les mots de passe et les jetons de session du menu ne doivent pas apparaître dans les URL. Cet endpoint n'accorde ni session d'administration ni accès à l'API.

`PUT /api/images?filename=...` accepte aussi le booléen `boot_menu_exempt` ; omets-le pour conserver la valeur actuelle. `GET /boot-menu-image?mac=...&image=...` sur le port HTTP de démarrage ne sert que les images explicitement exemptées et visibles par le client. Les images qui ont leur propre mot de passe s'authentifient toujours en HTTPS.

## Réplicas

Mets à niveau tous les réplicas avant d'activer la protection sur le primaire. Donne à chaque réplica un token d'API de portée admin, une connexion HTTPS de confiance vers le primaire et son propre certificat HTTPS d'administration, reconnu par ses clients au démarrage. Le réplica copie les vérificateurs via l'endpoint de synchronisation restreint et contrôle chacun d'eux face à la politique de l'image ou du menu correspondant avant de l'enregistrer. Un site distant peut déverrouiller sa dernière protection synchronisée quand le primaire est injoignable. S'il observe une politique protégée plus récente sans vérificateur correspondant, ce démarrage reste bloqué jusqu'à une synchronisation réussie. La suppression d'un mot de passe attend elle aussi une synchronisation réussie. Voir les [déploiements multi-site](multi-site.md) pour la configuration et le comportement en cas d'échec.
