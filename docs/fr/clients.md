#  Guide de gestion des clients

Guide complet pour gérer les clients de boot réseau avec contrôle d'accès basé sur MAC.

##  Table des matières

- [Vue d'ensemble](#vue-densemble)
- [Page de détail d'un client](#page-de-détail-dun-client)
- [Ajouter des clients](#ajouter-des-clients)
- [Permissions des clients](#permissions-des-clients)
- [Images publiques vs privées](#images-publiques-vs-privées)
- [Statistiques des clients](#statistiques-des-clients)
- [Opérations en masse](#opérations-en-masse)
- [Next Boot Action](#next-boot-action)
- [Prévisualiser le menu de boot d'un client](#prévisualiser-le-menu-de-boot-dun-client)
- [Booter depuis iSCSI ou AoE](#booter-depuis-iscsi-ou-aoe)
- [Profils de déploiement](#profils-de-déploiement)
- [Wake-on-LAN](#wake-on-lan)
- [Contrôle d'alimentation BMC](#contrôle-dalimentation-bmc)
- [Console distante](#console-distante)
- [Inventaire matériel](#inventaire-matériel)
- [Dépannage](#dépannage)

## Vue d'ensemble

Bootimus utilise un contrôle d'accès basé sur les adresses MAC pour gérer quels clients peuvent booter et à quels ISOs ils peuvent accéder. Ça apporte un contrôle granulaire sur ton environnement de boot réseau.

### Concepts clés

- **Client** : un périphérique de boot réseau identifié par adresse MAC
- **Client statique** : créé manuellement ou promu depuis discovered — un enregistrement permanent
- **Client découvert** : créé automatiquement quand un périphérique inconnu boote en PXE (comme un lease DHCP)
- **Enabled** : le client est autorisé à booter (apparaît dans le menu de boot)
- **Disabled** : le client ne peut pas booter (bloqué de l'accès au menu de boot)
- **Images assignées** : quand un client a des images assignées, il voit **uniquement ces images** (pas la liste publique complète)
- **Show Public Images** : quand activé en parallèle des images assignées, le client voit à la fois les images assignées et les images publiques
- **Next Boot Action** : un override d'image de boot one-time qui s'efface automatiquement après usage
- **Variables d'installation automatique** : des valeurs nommées disponibles dans les fichiers d'auto-installation sous la forme `{{VAR.<name>}}` ; les variables de groupe sont des valeurs par défaut, celles du client les surchargent (voir [Auto-Install](auto-install.md#variables))

### Auto-découverte de clients

Quand un périphérique inconnu boote en PXE, Bootimus crée automatiquement un enregistrement client **discovered** avec :
- L'adresse MAC issue de la requête PXE
- L'inventaire matériel (CPU, mémoire, fabricant, numéro de série, NIC)
- Activé avec les images publiques visibles par défaut

Les clients découverts apparaissent dans la table des clients avec un badge « Discovered ». Tu peux les promouvoir en clients statiques avec le bouton **« Make Static »**, qui les enregistre comme des entrées permanentes. Si un client précédemment supprimé reboote en PXE, il est automatiquement restauré.

### Modes de base de données

**Mode SQLite** :
- Clients stockés dans une base SQLite
- Assignations d'images stockées dans le champ JSON `allowed_images`
- Parfait pour les déploiements mono-serveur

**Mode PostgreSQL** :
- Clients stockés dans une base PostgreSQL
- Assignations d'images via table de relation many-to-many
- Meilleures performances pour les gros déploiements

## Page de détail d'un client

Cliquer sur une ligne de la liste des clients ouvre la page de détail de ce client plutôt que le formulaire d'édition. La page a sa propre adresse (`#clients/<mac>` dans la barre d'adresse) et le bouton retour du navigateur ramène à la liste.

La page affiche :

- **En-tête** : nom, adresse MAC, statique ou découvert, état activé, état d'inscription, dernier état d'installation sans surveillance, action de prochain démarrage en attente et groupe de clients.
- **Actions** : Edit (ouvre le formulaire d'édition habituel), Make Static, Wake, Next Boot, Installer (efface la machine et l'[installe sans surveillance](auto-install.md#installer-sans-écrire-de-fichier)), contrôle d'alimentation BMC avec l'état d'alimentation en direct, Open Console, Preview Menu, Capture Disk, Deploy Image et Delete. Les utilisateurs en lecture seule voient la page sans les boutons qui modifient quoi que ce soit.
- **Overview** : dernier démarrage, nombre de démarrages, jeu de bootloaders, images autorisées, cible SAN, fichier d'auto-installation, réglages BMC et horodatages.
- **Provisioning** : groupe de clients, prochain démarrage en attente, état d'installation et appartenance à un cluster Kubernetes, puis le profil de déploiement en vigueur (celui du client ou celui hérité de son groupe, avec un lien vers l'onglet Deployment Profiles), la règle d'inscription qui a inscrit le client avec l'heure à laquelle c'est arrivé (ou « manually added » pour les clients statiques), et un tableau des réglages effectifs listant l'image, le fichier d'auto-installation, la cible SAN, le jeu de bootloaders, la visibilité des images publiques, l'action au premier démarrage et l'image disque, avec la provenance de chaque valeur : le client lui-même, son profil, le profil du groupe, le groupe ou la valeur par défaut. Un client découvert qu'aucune règle ni personne n'a encore placé reçoit pour les administrateurs un bouton **Re-evaluate rules**, qui relance les règles d'inscription activées.
- **Activity** : nombre de démarrages, d'installations sans surveillance, de tâches d'imagerie disque et de remontées d'inventaire.
- **Hardware** : le dernier inventaire avec une vue d'historique qui met en évidence les valeurs qui ont changé d'une remontée à l'autre.
- **Installs** : les enregistrements d'installation sans surveillance avec leur état et leurs messages.
- **Timeline** : tous les événements enregistrés pour le client, fusionnés du plus récent au plus ancien : tentatives de démarrage, progression des installations, tâches d'imagerie disque, requêtes proxyDHCP encore conservées par l'enregistreur PXE Debug et, pour les administrateurs, entrées du journal d'audit concernant ce client. **Load more** remonte plus loin.

La chronologie est aussi disponible via l'API :

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8081/api/clients/timeline?mac=aa:bb:cc:dd:ee:ff&limit=50"

# Page suivante avec le curseur de la réponse précédente
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8081/api/clients/timeline?mac=aa:bb:cc:dd:ee:ff&before=2026-10-25T09:00:00Z"
```

Chaque élément a `time`, `kind` (`boot`, `install`, `disk`, `dhcp` ou `audit`), `title`, `detail` et `status` (`ok`, `failed`, `pending` ou `info`).

## Ajouter des clients

### Via l'interface web

1. Va sur le panneau admin : `http://your-server:8081`
2. Clique sur l'onglet **« Clients »**
3. Clique sur le bouton **« Add Client »**
4. Remplis les détails :
   - **MAC Address** : `00:11:22:33:44:55` (obligatoire)
   - **Name** : nom convivial (par ex. « Lab Server 1 »)
   - **Description** : détails supplémentaires (optionnel)
   - **Enabled** : coche pour autoriser le boot
5. Clique sur **« Create Client »**

### Via l'API

```bash
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients \
  -H "Content-Type: application/json" \
  -d '{
    "mac_address": "00:11:22:33:44:55",
    "name": "Lab Server 1",
    "description": "Dell PowerEdge R720",
    "enabled": true
  }'
```

### Format d'adresse MAC

Bootimus accepte les adresses MAC dans ces formats :
- `00:11:22:33:44:55` (séparée par des deux-points, préféré)
- `00-11-22-33-44-55` (séparée par des tirets, auto-convertie)
- `001122334455` (sans séparateurs, auto-convertie)

Tous les formats sont normalisés en minuscules séparés par des deux-points.

## Permissions des clients

### Choisir un jeu de bootloaders

Le jeu de bootloaders utilisé pour le téléchargement PXE initial est déterminé dans cet ordre :

1. Jeu de bootloaders du client
2. Jeu de bootloaders du groupe de clients
3. Jeu de bootloaders actif globalement

Sélectionne un jeu dans la boîte de dialogue d'édition du client, ou laisse **Default (global setting)**
pour hériter de son groupe, puis du réglage global.

La sélection par client et par groupe de clients nécessite le serveur proxyDHCP
intégré de Bootimus, car il utilise l'adresse MAC de la requête PXE pour annoncer
un nom de fichier de boot propre au jeu. Les serveurs DHCP externes continuent
d'annoncer leur nom de fichier configuré de façon statique et utilisent donc le
jeu actif globalement.

### Assigner des images à un client

**Via l'interface web** :
1. Clique sur **« Edit »** sur la ligne client
2. Sélectionne les images depuis la liste déroulante multi-sélection
3. Clique sur **« Update Client »**

**Via l'API** :
```bash
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/assign-images \
  -H "Content-Type: application/json" \
  -d '{
    "mac_address": "00:11:22:33:44:55",
    "image_filenames": [
      "ubuntu-24.04-live-server-amd64.iso",
      "debian-13.2.0-amd64-netinst.iso",
      "archlinux-2025.12.01-x86_64.iso"
    ]
  }'
```

### Voir les permissions d'un client

**Via l'interface web** :
- Les images assignées d'un client sont affichées dans la modal d'édition

**Via l'API** :
```bash
# Get client details including assigned images
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | jq
```

**Réponse** :
```json
{
  "success": true,
  "data": {
    "id": 1,
    "mac_address": "00:11:22:33:44:55",
    "name": "Lab Server 1",
    "description": "Dell PowerEdge R720",
    "enabled": true,
    "boot_count": 15,
    "last_boot": "2025-01-02T10:30:00Z",
    "allowed_images": [
      "ubuntu-24.04-live-server-amd64.iso",
      "debian-13.2.0-amd64-netinst.iso"
    ]
  }
}
```

## Images publiques vs privées

### Images publiques

Les images publiques sont disponibles pour **tous les clients**, y compris ceux non enregistrés.

**Cas d'usage** :
-  ISOs de secours/récupération
-  Outils de diagnostic réseau
-  Images de déploiement courantes
-  Environnements de lab ouverts

**Rendre une image publique** :
```bash
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=ubuntu.iso" \
  -H "Content-Type: application/json" \
  -d '{"public": true}'
```

### Images privées

Les images privées sont **uniquement disponibles pour les clients assignés**.

**Cas d'usage** :
-  Images sensibles ou sous licence
-  Déploiements spécifiques à un client
-  Environnements restreints
-  Images beta/test

**Rendre une image privée** :
```bash
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=windows.iso" \
  -H "Content-Type: application/json" \
  -d '{"public": false}'
```

### Matrice de contrôle d'accès

| État du client | Ce qu'ils voient |
|--------------|---------------|
| **Activé + Assigné** | Uniquement leurs images assignées |
| **Activé + Sans assignation** | Toutes les images publiques |
| **Désactivé** | Toutes les images publiques |
| **Non enregistré** | Toutes les images publiques |

## Statistiques des clients

Bootimus suit des statistiques de boot pour chaque client :

- **Boot Count** : nombre total de tentatives de boot
- **Last Boot** : timestamp du boot le plus récent
- **Success Rate** : pourcentage de boots réussis

### Voir les statistiques

**Via l'interface web** :
- Statistiques affichées dans la table des clients

**Via l'API** :
```bash
# Get all clients with statistics
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients | jq '.data[] | {name, boot_count, last_boot}'

# Get top clients by boot count
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients | \
  jq '.data | sort_by(.boot_count) | reverse | .[0:10] | .[] | {name, boot_count}'
```

### Logs de boot

Voir les logs de boot détaillés par client :

```bash
# Filter boot logs by MAC address
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/logs | \
  jq '.data[] | select(.mac_address=="00:11:22:33:44:55")'
```

## Opérations en masse

### Ajout en masse de clients

```bash
#!/bin/bash
# bulk-add-clients.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

# Format: MAC:NAME:DESCRIPTION
CLIENTS=(
  "00:11:22:33:44:01:Server-01:Production Web Server"
  "00:11:22:33:44:02:Server-02:Production Database Server"
  "00:11:22:33:44:03:Server-03:Production Cache Server"
  "00:11:22:33:44:10:Workstation-01:Developer Laptop"
  "00:11:22:33:44:11:Workstation-02:QA Testing Machine"
)

for entry in "${CLIENTS[@]}"; do
  IFS=':' read -r mac name description <<< "$entry"

  curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients \
    -H "Content-Type: application/json" \
    -d "{
      \"mac_address\":\"$mac\",
      \"name\":\"$name\",
      \"description\":\"$description\",
      \"enabled\":true
    }"

  echo "Added $name ($mac)"
  sleep 0.5
done
```

### Assignation d'images en masse

```bash
#!/bin/bash
# bulk-assign-images.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

# Assign Ubuntu and Debian to all servers
SERVER_MACS=(
  "00:11:22:33:44:01"
  "00:11:22:33:44:02"
  "00:11:22:33:44:03"
)

IMAGES='["ubuntu-24.04-live-server-amd64.iso","debian-13.2.0-amd64-netinst.iso"]'

for mac in "${SERVER_MACS[@]}"; do
  curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/assign-images \
    -H "Content-Type: application/json" \
    -d "{\"mac_address\":\"$mac\",\"image_filenames\":$IMAGES}"

  echo "Assigned images to $mac"
done
```

### Activer/Désactiver en masse

```bash
#!/bin/bash
# bulk-enable.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

# Get all clients and enable them
macs=$(curl -H "Authorization: Bearer $TOKEN" -s http://localhost:8081/api/clients | \
  jq -r '.data[].mac_address')

for mac in $macs; do
  curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=$mac" \
    -H "Content-Type: application/json" \
    -d '{"enabled":true}'
  echo "Enabled $mac"
done
```

### Exporter la liste des clients

```bash
#!/bin/bash
# export-clients.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"

echo "MAC Address,Name,Description,Enabled,Boot Count,Last Boot"

curl -H "Authorization: Bearer $TOKEN" -s http://localhost:8081/api/clients | \
  jq -r '.data[] | [.mac_address, .name, .description, .enabled, .boot_count, .last_boot] | @csv'
```

### Importer des clients depuis CSV

```bash
#!/bin/bash
# import-clients.sh

ADMIN_PASSWORD="${ADMIN_PASSWORD:-your-password}"
CSV_FILE="clients.csv"

# Skip header line and process CSV
tail -n +2 "$CSV_FILE" | while IFS=',' read -r mac name description enabled; do
  # Remove quotes from CSV values
  mac=$(echo $mac | tr -d '"')
  name=$(echo $name | tr -d '"')
  description=$(echo $description | tr -d '"')
  enabled=$(echo $enabled | tr -d '"')

  curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients \
    -H "Content-Type: application/json" \
    -d "{
      \"mac_address\":\"$mac\",
      \"name\":\"$name\",
      \"description\":\"$description\",
      \"enabled\":$enabled
    }"

  echo "Imported $name ($mac)"
done
```

## Next Boot Action

Définit une image de boot one-time pour un client. Au prochain boot PXE, le client démarre cette image sans attendre dans le menu. L'action s'efface automatiquement après usage — les boots suivants reviennent à la normale.

### Via l'interface web

1. Clique sur **« Next Boot »** sur une ligne client
2. Sélectionne une image dans la liste déroulante
3. Clique sur **« Set Next Boot »** pour juste définir l'image, ou **« Set & Wake »** pour envoyer aussi un paquet Wake-on-LAN

### Via l'API

```bash
# Set next boot image
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients/next-boot \
  -H "Content-Type: application/json" \
  -d '{"mac_address":"00:11:22:33:44:55","image_filename":"ubuntu-24.04.iso"}'

# Clear next boot action
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/clients/next-boot \
  -H "Content-Type: application/json" \
  -d '{"mac_address":"00:11:22:33:44:55","image_filename":""}'
```

### Comportement

- Le client démarre l'image directement, sans attendre dans le menu
- Ça marche aussi quand le menu réseau est verrouillé par un mot de passe. Le reste du menu reste verrouillé. Les images qui ont leur propre mot de passe et les cibles SAN attendent toujours que quelqu'un déverrouille le menu
- Si le client ne boote pas avant que l'action soit consommée, le next boot s'efface à la première requête PXE
- Les groupes vides sont masqués du menu quand un client a des images assignées

## Prévisualiser le menu de boot d'un client

Génère le script iPXE exact qu'un client recevra sans attendre qu'il boote en PXE. La prévisualisation n'a aucun effet de bord : rien n'est écrit dans le log de boot, l'action next boot du client n'est pas consommée, et l'état d'enrôlement cluster n'est pas touché.

### Via l'interface web

- Clique sur **« Preview Menu »** sur une ligne client, ou
- Ouvre **Boot Menu** → **Preview as Client** et saisis une adresse MAC (ou laisse `unknown` pour un client non enregistré). L'émulateur à côté des réglages charge le menu de ce client ; **Open with script** l'ouvre avec le script

La prévisualisation s'ouvre dans un émulateur qui exécute le script comme iPXE, sur un écran de 80 sur 25 caractères. Une seconde vue contient le script lui-même avec ses boutons **Copy** et **Download**. La fenêtre indique aussi si la MAC correspond à un client enregistré, s'il recevrait le menu normal ou un boot d'installation cluster, et l'éventuelle image next boot en attente.

### Utiliser l'émulateur

- Clique sur l'écran ou atteins-le avec Tab, puis utilise les flèches, Page préc., Page suiv., Début, Fin, Entrée, Échap et les touches de raccourci comme sur un client. Tu peux aussi cliquer sur une entrée ou utiliser les boutons **Up**, **Down**, **Enter** et **Esc**. Tab ou Maj+Tab quitte l'écran.
- L'entrée sélectionnée et sa position sont écrites sous l'écran, et les lecteurs d'écran peuvent lire tout le menu sous forme de texte.
- Le compte à rebours est arrêté jusqu'à ce que tu cliques sur **Run the countdown** : rien n'est choisi pendant que tu lis. Le texte sous l'écran indique l'entrée qu'un client lancerait.
- Le choix d'une entrée se termine par un résultat : le noyau avec ses arguments et ses fichiers associés, le disque réseau, le programme auquel le client passerait la main, ou un redémarrage. Rien n'est téléchargé ni démarré. **Carry on as if it failed** suit la gestion d'erreurs du script.
- **Firmware** bascule entre UEFI et BIOS, pour les scripts qui les traitent différemment.
- Ce que l'émulateur ne peut pas reproduire est indiqué sous l'écran : commandes inconnues, paramètres client sans valeur connue, images et couleurs exactes. Un script qui ne s'arrête jamais est interrompu après 2000 commandes.

Sur la page **Boot Menu**, l'émulateur montre aussi les réglages pas encore enregistrés, signalés comme tels. Un nouveau mot de passe doit être enregistré avant de pouvoir être testé.

L'émulateur suit les chargeurs iPXE actuels. L'ancien jeu `default` n'a pas de formulaires de mot de passe : les clients qui l'utilisent ne peuvent pas afficher ces invites. L'écran d'un client peut aussi différer à cause de sa résolution, de sa police et des caractères hors ASCII.

### Tester les mots de passe

Les administrateurs peuvent saisir un vrai mot de passe dans une invite émulée. Bootimus le vérifie avec le même code que pour les clients, et le menu continue ensuite comme sur un client : un mauvais mot de passe est refusé, le bon déverrouille le menu ou l'image. Cela vaut pour le mot de passe du menu, les mots de passe d'image et les images affichées dans le menu verrouillé.

- Les mots de passe sont envoyés dans le corps d'une requête HTTPS, jamais dans une URL, et ne sont ni journalisés ni conservés dans le navigateur. Sans HTTPS d'administration, l'émulateur montre le menu « unavailable » que reçoivent les clients.
- Chaque utilisateur a droit à 20 essais par minute. Ils sont comptés séparément des clients : un test ne bloque jamais un client.
- Les utilisateurs en lecture seule voient l'invite, mais tester un mot de passe demande un administrateur.

### Via l'API

```bash
# Preview for a specific client
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8081/api/clients/menu-preview?mac=00:11:22:33:44:55"

# Preview the anonymous menu an unregistered client gets
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients/menu-preview
```

Les données de la réponse contiennent `mac`, `known_client`, `client_name`, `next_boot_image`, `kind` (`menu` ou `install`), `script` et `script_url`, l'adresse depuis laquelle un client le chargerait. Le paramètre facultatif `draft` accepte un objet JSON avec des réglages Boot Menu non enregistrés (`title`, `menu_timeout`, `default_menu_item`, `locked_menu_local_boot`, `locked_menu_timeout`). Les utilisateurs en lecture seule peuvent appeler cet endpoint. Les mots de passe des cibles SAN sont masqués pour eux.

## Booter depuis iSCSI ou AoE

Les clients peuvent booter un système d'exploitation qui réside sur un disque SAN plutôt que sur un disque local. Bootimus confie le disque au firmware avec la commande `sanboot` d'iPXE, donc tout ce qui peut booter depuis un SAN avec iPXE fonctionne ici : cibles iSCSI et ATA-over-Ethernet, et images disque brutes servies en HTTP. Bootimus n'héberge pas les disques ; pointe une cible vers un serveur de stockage que tu exploites déjà.

### Définir une cible

**Clients** → **SAN Targets** → **Add SAN Target** :

| Champ | Signification |
|-------|---------------|
| Name | Affiché dans le menu de boot sous « Boot from SAN: *name* » |
| SAN URI | L'URI SAN iPXE, par exemple `iscsi:10.0.0.5::::iqn.2024-01.lan:disk0`, `aoe:e0.0` ou `http://10.0.0.5/disk.img` |
| Initiator IQN | Optionnel. `{{MAC}}` est remplacé par l'adresse MAC du client sans les deux-points, pour qu'une seule cible serve plusieurs clients avec des noms d'initiateur distincts |
| CHAP | Nom d'utilisateur et mot de passe optionnels, plus les identifiants CHAP inverse (mutuel) si la cible l'exige |

Le format d'URI iSCSI est `iscsi:<server>:<protocol>:<port>:<lun>:<iqn>`. Laisse le protocole, le port et le LUN vides pour les valeurs par défaut, comme dans l'exemple ci-dessus.

### Assigner une cible

Ouvre un client (ou un groupe de clients) et choisis la cible sous **SAN Target**. Un client sans cible propre hérite de celle du groupe. Le menu du client gagne une entrée « Boot from SAN » ; coche **Boot from SAN by default** pour en faire l'entrée sur laquelle le menu retombe à l'expiration du timeout, de sorte qu'une machine redémarrée reparte directement depuis le SAN. Une image next boot en attente reste prioritaire, et les images habituelles restent sélectionnables.

Pour un boot SAN ponctuel, choisis la cible dans **Next Boot** ; elle apparaît après les images et s'efface après un boot comme toute autre action next boot.

### Exemples de cibles

Une cible Linux avec `tgt` :

```bash
sudo tgtadm --lld iscsi --op new --mode target --tid 1 -T iqn.2024-01.lan:disk0
sudo tgtadm --lld iscsi --op new --mode logicalunit --tid 1 --lun 1 -b /srv/iscsi/disk0.img
sudo tgtadm --lld iscsi --op bind --mode target --tid 1 -I ALL
```

URI de la cible : `iscsi:10.0.0.5::::iqn.2024-01.lan:disk0`

Avec LIO (`targetcli`), crée un backstore fileio ou block, un iqn, un LUN et un portal, puis désactive l'authentification pour le TPG ou définis `userid`/`password` (et `mutual_userid`/`mutual_password`) pour qu'ils correspondent aux champs CHAP ici.

**Windows** s'installe et boote depuis iSCSI grâce au SAN hook d'iPXE : lance l'installeur Windows depuis le menu pendant que le client a une cible assignée, et l'installeur voit le disque iSCSI comme un disque local. Après l'installation, coche **Boot from SAN by default** pour que la machine y revienne à chaque boot. Windows a besoin du pilote réseau de la carte depuis laquelle il a booté ; la plupart des cartes Intel et Realtek récentes sont couvertes par l'installeur.

### Mises en garde

- Les identifiants CHAP sont placés dans le script iPXE, que le client récupère en HTTP non chiffré au boot. Considère le réseau de boot comme de confiance, comme tu le fais déjà pour les fichiers de réponse d'auto-installation.
- Le `sanboot` d'iPXE exige un bootloader sur le disque SAN ; il n'installe rien.
- Les utilisateurs en lecture seule voient les cibles mais pas les mots de passe CHAP.

## Profils de déploiement

Quand plusieurs clients doivent recevoir la même image, les mêmes comptes et réglages d'installation, la même cible SAN ou le même jeu de bootloaders, place ces réglages dans un profil de déploiement et assigne le profil aux clients ou à leur groupe au lieu de remplir chaque client. Les réglages propres d'un client l'emportent toujours sur son profil, et le profil d'un client l'emporte sur celui de son groupe. L'éditeur de client affiche les **Effective settings** qui en résultent. Voir le [guide des profils de déploiement](deployment-profiles.md) pour l'ordre de priorité, les actions au premier démarrage et des exemples, et sa section sur les [règles d'inscription automatique](deployment-profiles.md#règles-dinscription-automatique) pour placer automatiquement les machines nouvellement découvertes dans un groupe et un profil.

## Wake-on-LAN

Envoie un magic packet WOL pour réveiller un client à distance. Combine avec **Next Boot** pour réveiller une machine et lui faire booter une image spécifique.

### Réveiller un groupe

**Wake All (WOL)** réveille les membres activés avec l'adresse de broadcast enregistrée du groupe, ou la valeur par défaut du serveur si le champ est vide. Les boutons **Wake** individuels utilisent la valeur par défaut du serveur : vérifie donc la valeur du groupe si les réveils individuels fonctionnent mais pas ceux du groupe.

Bootimus envoie le premier paquet avant d'annoncer que le réveil du groupe a commencé. Si cet envoi échoue, l'erreur apparaît dans l'interface et les autres membres ne sont pas tentés. Sinon, les paquets restants sont envoyés en arrière-plan avec le délai d'échelonnement configuré. Consulte les entrées `ClientGroup wake` du journal du serveur pour les échecs ultérieurs. Un envoi réussi ne confirme pas qu'une machine s'est réveillée.

### Via l'API

```bash
# Wake a client
curl -H "Authorization: Bearer $TOKEN" -X POST "http://localhost:8081/api/clients/wake?mac=00:11:22:33:44:55"

# Wake with custom broadcast address
curl -H "Authorization: Bearer $TOKEN" -X POST "http://localhost:8081/api/clients/wake?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"broadcast_addr":"192.168.1.255"}'
```

## Contrôle d'alimentation BMC

Les clients équipés d'un contrôleur de gestion (BMC) peuvent être allumés, éteints et redémarrés depuis la boîte de dialogue d'édition du client, depuis les actions groupées d'un groupe de clients et depuis les tâches planifiées. Deux protocoles sont pris en charge :

| Protocole | Matériel type | Port par défaut | Notes |
|---|---|---|---|
| **Redfish** (par défaut) | Serveurs avec iDRAC, iLO, XClarity, OpenBMC ou tout autre BMC DMTF Redfish | 443 | HTTPS avec authentification basic |
| **Intel AMT** | Ordinateurs de bureau professionnels et mini PC avec Intel vPro, comme la gamme Dell OptiPlex Micro | 16992 (16993 avec TLS) | Authentification HTTP digest ; AMT doit d'abord être provisionné dans la configuration du firmware (MEBx) |

L'hôte BMC est toujours défini par client, car chaque BMC a sa propre adresse. Le protocole, le port, le nom d'utilisateur, le mot de passe et l'option *Skip TLS verify* peuvent être définis par client ou hérités du groupe de clients : pour un parc de machines identiques, les identifiants ne sont à saisir qu'une fois.

Pour Intel AMT, le port choisit le transport : laisse-le vide ou mets 16992 pour du HTTP simple, ou mets 16993 pour TLS. Coche *Skip TLS verify* quand la machine utilise son certificat auto-signé.

### Actions d'alimentation

Les mêmes noms d'action valent pour les deux protocoles :

| Action | Redfish | Intel AMT |
|---|---|---|
| `On` | On | Power On |
| `ForceOff` | ForceOff | Power Off (Soft) |
| `ForceRestart` | ForceRestart | Master Bus Reset |
| `GracefulShutdown` | GracefulShutdown | Power Off (Soft, Graceful) |
| `GracefulRestart` | GracefulRestart | Master Bus Reset (Graceful) |

Avec Intel AMT, les actions d'arrêt propre ne sont proposées que lorsque la machine est allumée et que l'[Intel Local Manageability Service](https://github.com/intel/lms) tourne dans le système d'exploitation. Bootimus vérifie les états que la machine annonce à ce moment-là et signale une erreur claire au lieu de se rabattre sur une coupure brutale.

### Via l'API

```bash
# Définir le protocole et les identifiants d'un client
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients/update?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"bmc_protocol":"amt","ipmi_host":"192.168.1.50","ipmi_username":"admin","ipmi_password":"secret"}'

# Interroger l'état d'alimentation
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/power/status?mac=00:11:22:33:44:55"

# Envoyer une action d'alimentation
curl -H "Authorization: Bearer $TOKEN" -X POST "http://localhost:8081/api/clients/power?mac=00:11:22:33:44:55&action=On"
```

`bmc_protocol` accepte `redfish` ou `amt`. Laisse-le vide sur un client pour hériter du protocole du groupe ; un protocole vide partout signifie Redfish.

## Console distante

Les clients ayant un hôte BMC configuré disposent d'un bouton **Open Console** dans la boîte de dialogue d'édition du client et d'un bouton **Console** dans la liste des clients. Il ouvre une console série interactive dans le navigateur, relayée par Bootimus via un WebSocket, pour suivre une machine pendant le POST, la configuration du firmware et l'installeur sans écran branché. La console est réservée aux administrateurs, une session par client à la fois, et se ferme après 30 minutes sans activité.

| Protocole | Transport | Prérequis |
|---|---|---|
| **Intel AMT** | Serial-over-LAN via le service de redirection AMT, implémenté nativement par Bootimus sur le port 16994 (16995 quand le client utilise le port de gestion TLS 16993) | SOL et l'écouteur de redirection activés dans MEBx sous *Remote Control*, ou dans l'interface web AMT sous *Remote Control* → *Redirection* ; les mêmes utilisateur et mot de passe que pour le contrôle d'alimentation |
| **Redfish** | IPMI Serial-over-LAN en exécutant `ipmitool sol activate` sur l'hôte Bootimus | `ipmitool` dans le `PATH` (l'image Docker l'inclut), le port UDP 623 joignable sur le BMC, et SOL activé pour l'utilisateur BMC. Le port Redfish n'est pas utilisé pour la console |

La console série n'affiche que ce que le firmware ou le système d'exploitation écrit sur le port série. Sur la plupart des serveurs, cela veut dire activer *Console Redirection* dans la configuration BIOS ou UEFI, et sous Linux ajouter `console=ttyS0,115200` (ou `ttyS1`, selon la carte) à la ligne de commande du kernel. Les machines Intel AMT redirigent COM1 à 115200 bauds une fois SOL activé. Si l'écran reste vide, appuie sur Entrée ; si rien n'apparaît pendant le boot, la redirection de console n'est pas activée dans le firmware.

Les frappes clavier sont envoyées telles quelles, donc les raccourcis habituels du terminal fonctionnent. Fermer la boîte de dialogue ou cliquer sur **Disconnect** termine la session et, pour IPMI, désactive la charge utile SOL sur le BMC pour que la connexion suivante reparte proprement.

### Via l'API

L'endpoint est un WebSocket sur `/api/clients/console?mac=...` sur le port admin. Les navigateurs ne peuvent pas envoyer d'en-tête `Authorization` sur un WebSocket, le JWT est donc passé soit comme seconde entrée `Sec-WebSocket-Protocol` après `bearer`, soit comme paramètre de requête `token`. Les trames binaires transportent la sortie de la console et les frappes clavier ; les trames texte envoyées par Bootimus sont des messages d'état JSON tels que `{"type":"connected","message":"..."}`.

```bash
# websocat example: interactive console for a client
websocat --binary "ws://localhost:8081/api/clients/console?mac=00:11:22:33:44:55&token=$TOKEN"
```

## Inventaire matériel

Bootimus collecte les infos matérielles des clients PXE pendant le boot, dont :
- CPU, mémoire, plateforme et architecture
- Fabricant, nom de produit et numéro de série
- UUID et infos chip du NIC
- Adresse IP

Visualise l'inventaire depuis la modal **Edit & Assign Images** pour n'importe quel client, ou via l'API :

```bash
# Latest inventory
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/inventory?mac=00:11:22:33:44:55"

# Inventory history
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/inventory/history?mac=00:11:22:33:44:55&limit=10"
```

## Dépannage

### Le client ne voit pas le menu de boot

**Symptômes** : le client boote mais affiche un menu vide ou « No boot images available »

**Causes possibles** :
1. Le client est désactivé
2. Aucune image publique disponible
3. Aucune image assignée au client
4. Toutes les images sont désactivées

**Solution** :
```bash
# Check client status
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | jq

# Enable client
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"enabled":true}'

# Check available images
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/images | jq '.data[] | {filename, enabled, public}'

# Make images public
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/images?filename=ubuntu.iso" \
  -H "Content-Type: application/json" \
  -d '{"public":true,"enabled":true}'
```

### Boot from Local Disk revient au menu ou s'arrête

**Symptômes** : choisir **Boot from Local Disk** (ou laisser le délai du menu expirer dessus) affiche « Network setup failed », revient au menu, ou laisse la machine sur une invite du firmware au lieu de démarrer le système d'exploitation du disque.

**Fonctionnement** : en UEFI, iPXE ne peut pas démarrer directement un système d'exploitation local, Bootimus rend donc la main au firmware. Sur les clients BIOS, le menu essaie d'abord `sanboot --drive 0x80`, qui démarre directement le premier disque dur. Sur les clients UEFI, iPXE se termine avec un statut d'échec pour que le firmware passe à l'entrée suivante de son ordre de démarrage. Les clients qui chaînent les bootloaders Bootimus publiés avant l'introduction de ce comportement ont besoin du `bootimus.efi`, `ipxe.efi` ou `undionly.kpxe` à jour ; Bootimus les sert automatiquement en TFTP et en HTTP.

**Liste de vérification** :
1. Place l'entrée de démarrage réseau en premier et le disque local en second dans l'ordre de démarrage du firmware. Le firmware ne continue vers le disque que lorsqu'une autre entrée suit le PXE.
2. En UEFI, assure-toi que le disque a une entrée de démarrage (par exemple `EFI/BOOT/BOOTX64.EFI` ou une entrée Windows Boot Manager enregistrée). Certains firmwares s'arrêtent sur un écran de configuration quand iPXE rend la main et que rien d'autre n'est amorçable.
3. Si tu sers ton propre build d'iPXE au lieu des bootloaders fournis, ajoute la même gestion au script qui chaîne `menu.ipxe` : au retour du chain, teste `isset ${localboot}` et fais `exit 1`.

### Adresse MAC non détectée

**Symptômes** : les logs de boot affichent une adresse MAC « unknown »

**Causes possibles** :
1. iPXE ne peut pas détecter l'adresse MAC depuis l'interface réseau
2. Le client utilise plusieurs interfaces réseau

**Solution** :
```bash
# Check boot logs for actual IP address
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/logs | jq '.data[] | {mac_address, ip_address}'

# Register client by IP if MAC is unknown
# (Note: Less reliable, IP may change)
```

### Les images assignées ne s'affichent pas

**Symptômes** : le client ne voit que les images publiques, pas celles assignées

**Causes possibles** :
1. Client non activé
2. Images non activées
3. Mauvais format d'adresse MAC
4. Problème de sync base de données

**Solution** :
```bash
# Verify client exists and is enabled
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | jq

# Verify image assignments
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" | \
  jq '.data.allowed_images'

# Re-assign images
curl -H "Authorization: Bearer $TOKEN" -X POST http://localhost:8081/api/assign-images \
  -H "Content-Type: application/json" \
  -d '{
    "mac_address":"00:11:22:33:44:55",
    "image_filenames":["ubuntu.iso","debian.iso"]
  }'

# Check database directly (SQLite)
sqlite3 data/bootimus.db "SELECT * FROM clients WHERE mac_address='00:11:22:33:44:55';"
```

### Erreur de client en doublon

**Symptômes** : « Client already exists » ou erreur de contrainte UNIQUE

**Cause** : adresse MAC déjà enregistrée

**Solution** :
```bash
# Find existing client
curl -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/clients | \
  jq '.data[] | select(.mac_address=="00:11:22:33:44:55")'

# Update existing client instead
curl -H "Authorization: Bearer $TOKEN" -X PUT "http://localhost:8081/api/clients?mac=00:11:22:33:44:55" \
  -H "Content-Type: application/json" \
  -d '{"name":"Updated Name","enabled":true}'

# Or delete and re-create
curl -H "Authorization: Bearer $TOKEN" -X DELETE "http://localhost:8081/api/clients?mac=00:11:22:33:44:55"
```

## Étapes suivantes

-  Configure la [Gestion des images](images.md) pour ajouter des ISOs
-  Utilise la [Console d'administration](admin.md) pour la gestion
-  Configure la [Configuration DHCP](dhcp.md) pour le boot réseau
-  Consulte les [Logs de boot](admin.md#logs-de-boot) pour le monitoring

## Statistiques de démarrage natif Raspberry Pi / TFTP

Un Pi qui démarre directement depuis son firmware ne demande jamais de menu iPXE ni
d'image de démarrage HTTP, ces requêtes ne peuvent donc pas mettre à jour ses
statistiques. Pour compter ces démarrages :

1. Enregistre le client par son adresse MAC, puis ouvre **Clients → Edit**.
2. Règle **Native TFTP boot file** sur le chemin exact du noyau affiché dans le
   journal TFTP, par exemple `ec84083c/kernel7.img`. Inclus le répertoire propre à ce client.
3. Enregistre et redémarre le client. **Boot Count**, **Last Boot** et la chronologie
   d'activité se mettent à jour une fois le transfert du noyau terminé.

Utilise un fichier noyau, pas `config.txt`, `cmdline.txt` ni un fichier de firmware :
ceux-ci peuvent être demandés pendant la découverte sans qu'il y ait de démarrage.
Les noms de noyau personnalisés fonctionnent aussi. Chaque chemin demandé ne peut
appartenir qu'à un seul client. Un nom de fichier commun à la racine ne permet pas
d'identifier un client ; configure d'abord un répertoire propre au numéro de série
ou un autre préfixe TFTP unique. Le champ de l'API est `native_tftp_boot_file` ;
une chaîne vide le désactive.

Cela fonctionne avec un DHCP externe et des relais, car la MAC n'est pas déduite de
l'adresse IP source ni du numéro de série du Pi. Seules les statistiques changent :
ni le DHCP, ni les chemins TFTP, ni les permissions d'images, ni la protection par
mot de passe. Le client reste **Static** s'il a été enregistré à la main ; ce libellé
n'indique pas s'il a démarré.

Une entrée d'activité réussie signifie que **le fichier configuré a été transféré**,
pas que le système a démarré. Les transferts échoués ne comptent pas. Les transferts
suivants dans les 30 secondes après le transfert compté sont ignorés, y compris
après un redémarrage du serveur ; un vrai redémarrage dans cette fenêtre est donc
ignoré lui aussi, car TFTP n'a pas d'identifiant de session de démarrage. Les
réplicas tiennent leurs propres statistiques de transfert.
