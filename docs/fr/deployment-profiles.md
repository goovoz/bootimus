# Profils de déploiement et règles d'inscription

Un profil de déploiement est un ensemble nommé de réglages qui décident de ce sur quoi un client démarre : une image, la façon de l'installer (comptes, disque, langue, paquets), une cible SAN, un jeu de bootloaders et une action facultative au premier démarrage. Assigne un profil à un client ou à un groupe de clients et chaque membre reçoit ces réglages à chaque démarrage. Modifie le profil et le changement s'applique immédiatement à tous, car rien n'est copié dans les clients. Les machines déjà installées ne changent pas ; les réglages d'installation s'appliquent à la prochaine installation.

## Table des matières

- [Ce que contient un profil](#ce-que-contient-un-profil)
- [Priorité](#priorité)
- [Actions au premier démarrage](#actions-au-premier-démarrage)
- [Créer et assigner des profils](#créer-et-assigner-des-profils)
- [Réglages effectifs](#réglages-effectifs)
- [Exemples](#exemples)
- [Via l'API](#via-lapi)
- [Règles d'inscription automatique](#règles-dinscription-automatique)

## Ce que contient un profil

| Champ | Effet au démarrage |
|-------|----------------|
| Image | Toujours proposée dans le menu du client, même si elle est privée et absente de la liste autorisée du client ou du groupe |
| Réglages d'installation | Comptes, disque, langue, paquets et commandes finales ; Bootimus écrit le fichier de réponses à partir d'eux. Voir [Installer sans écrire de fichier](auto-install.md#installer-sans-écrire-de-fichier) |
| Fichier d'auto-installation | Ton propre fichier de réponses, à la place des réglages d'installation. Utilisé pour les images qui ont une installation sans surveillance, sauf si le client a son propre fichier |
| Cible SAN et « boot from SAN by default » | Ajoute l'entrée SAN au menu et, si la case est cochée, en fait l'entrée sur laquelle le menu retombe |
| Jeu de bootloaders | Les binaires iPXE servis au client par proxyDHCP et TFTP |
| Images publiques | Affiche ou masque les images publiques pour les membres, ou laisse le réglage du client tel quel |
| Action au premier démarrage | Installer une fois l'image du profil sans surveillance, ou déployer une image disque Clonezilla, au prochain démarrage du client |

## Priorité

Chaque champ est résolu séparément, de la source la plus spécifique à la moins spécifique :

1. La valeur propre du client, définie sur le client lui-même.
2. Le profil du client.
3. Le profil du groupe du client.
4. La valeur propre du groupe de clients, pour les champs qu'un groupe porte (fichier d'auto-installation, jeu de bootloaders, cible SAN).
5. La valeur globale par défaut.

Un client qui a son propre jeu de bootloaders le garde donc même si son profil en désigne un autre, et le profil d'un groupe ne compte que pour les clients qui n'ont ni la valeur ni de profil à eux. Un client dont les images publiques sont désactivées les garde désactivées quoi que dise son profil ; un client qui affiche les images publiques suit le profil.

L'option « boot from SAN by default » fait exception : elle est active dès que le client, son profil, le profil de son groupe ou son groupe l'active.

## Actions au premier démarrage

Les actions au premier démarrage sont destinées aux nouvelles machines. Une machine qui a démarré une [image de nœud](kubernetes.md), pour Sidero Omni ou un cluster, n'en reçoit jamais d'elle-même, même après que tu l'as retirée de là.

**Installer l'image.** La première fois qu'un client avec ce profil démarre sur le réseau, il installe l'image du profil sans que personne ait à choisir. Il ne le fait qu'une fois. Dès que l'installateur a récupéré ses réglages, l'installation compte comme utilisée : une machine qui échoue à mi-chemin, ou ne donne plus de nouvelles, démarre sur son disque au lieu d'être effacée de nouveau. Pour la réinstaller, coche-la dans **Clients** et clique sur **Installer**.

Avec des réglages d'installation, la machine affiche un avertissement de dix secondes avant de commencer, avec la possibilité de l'ignorer. Avec ton propre fichier d'auto-installation, l'image est l'entrée par défaut du menu tant que l'installateur n'a pas récupéré le fichier. Une action de prochain démarrage en attente l'emporte sur cette entrée par défaut.

> **N'importe qui sur le réseau de démarrage peut demander une installation.** Une machine n'est connue que par ce qu'elle déclare d'elle-même, et un programme sur le même réseau peut déclarer la même chose. Avec une installation au premier démarrage, tout ce qui correspond au client, au groupe ou à la règle d'inscription reçoit les réglages d'installation, y compris les comptes, les empreintes de mots de passe, les clés SSH et les secrets présents dans tes commandes ou ton fichier de réponses. Personne n'est là pour saisir le mot de passe de l'image, il n'est donc pas demandé. Sépare le réseau de démarrage des autres machines, donne à ces installations des comptes dédiés, et change ou supprime ensuite les secrets temporaires. Pour ne donner les réglages qu'aux machines que tu as choisies, ne mets pas d'action au premier démarrage et clique sur **Installer** pour chaque machine.

**Déployer l'image disque.** La première fois qu'un client avec ce profil demande son menu, Bootimus met en file un déploiement Clonezilla de l'[image disque](disk-imaging.md) choisie sur le premier disque du client et le fait démarrer directement sur cette tâche. La tâche n'est mise en file qu'une fois par client et par image ; annule-la depuis **Disk Images** si tu changes d'avis. L'imagerie disque doit être prête (NFS activé et outil Clonezilla téléchargé), sinon la tentative est journalisée et le menu normal est servi.

## Créer et assigner des profils

1. Ouvre **Clients** → **Deployment Profiles** et clique sur **Add Deployment Profile**.
2. Choisis l'image, la façon de l'installer, la cible SAN, le jeu de bootloaders et l'action au premier démarrage voulus ; laisse vide tout ce que le client ou le groupe doit continuer à décider lui-même.
3. Assigne-le : modifie un client et choisis le profil sous **Deployment Profile**, ou modifie un groupe de clients pour que chaque membre en hérite.

Les clients qui ont leur propre profil l'affichent sous forme de badge dans la liste des clients. **Dupliquer** crée un nouveau profil à partir d'un profil existant et conserve ses mots de passe enregistrés. Supprimer un profil le retire de tous les clients et groupes qui l'utilisaient, et annule les installations qui l'attendaient.

## Réglages effectifs

Comme une valeur peut venir de plusieurs endroits, l'éditeur de client affiche un bloc **Effective settings** qui liste ce qui est réellement en vigueur pour cette machine et d'où vient chaque valeur : le client lui-même, son profil, le profil de son groupe, son groupe ou la valeur par défaut. La même information est disponible avec `GET /api/clients/effective?mac=<MAC>`, et l'aperçu du menu indique quel profil s'est appliqué.

## Exemples

**Installation d'Ubuntu sans intervention.** Crée un profil avec l'image Ubuntu, des réglages d'installation et l'action au premier démarrage réglée sur l'installation. Assigne-le à un groupe de clients. Les nouvelles machines ajoutées à ce groupe s'installent toutes seules à leur prochain démarrage PXE, puis démarrent sur leur propre disque.

**Des comptes différents selon les machines.** Crée un profil par type de machine, par exemple `web-servers` avec les clés SSH de ton équipe et `classroom` avec un compte étudiant partagé. Laisse l'image vide pour choisir le système d'exploitation à chaque fois que tu cliques sur **Installer**.

**Démarrage iSCSI en salle de TP.** Crée un profil avec la cible SAN de la salle et « boot from SAN by default » coché, et assigne-le au groupe de clients de la salle. Chaque machine retombe alors sur son disque iSCSI après le délai du menu, tandis que le reste du menu reste disponible pour le dépannage.

**Déploiement d'une image de référence.** Capture une machine de référence avec **Capture Disk**, puis crée un profil dont l'action au premier démarrage déploie cette image disque. Assigne le profil à un client quand il faut le réimager ; le déploiement est mis en file à sa prochaine demande de menu et la tâche apparaît sous **Disk Images**.

## Via l'API

```bash
# Créer un profil
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"lab-ubuntu","image_filename":"ubuntu-24.04-live-server-amd64.iso","auto_install_file":"ubuntu/lab.yaml","first_boot_action":"install"}' \
  http://localhost:8081/api/deployment-profiles

# Créer un profil avec des réglages d'installation
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"web-servers","setup":{"system":"linux","language":"en_GB","keyboard":"gb","timezone":"Europe/London","packages":["htop"],"accounts":[{"username":"ops","admin":true,"ssh_keys":["ssh-ed25519 AAAA..."]}]}}' \
  http://localhost:8081/api/deployment-profiles

# Effacer deux machines et les installer maintenant
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"clients":["aa:bb:cc:dd:ee:ff","aa:bb:cc:dd:ee:00"],"profile_id":2,"image_filename":"debian-13.iso","start":"now"}' \
  http://localhost:8081/api/installs/order

# L'assigner à un client
curl -X PUT -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"profile_id":1}' "http://localhost:8081/api/clients?mac=aa:bb:cc:dd:ee:ff"

# Voir ce qui est en vigueur pour ce client et d'où vient chaque valeur
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8081/api/clients/effective?mac=aa:bb:cc:dd:ee:ff"
```

Les groupes de clients acceptent `profile_id` de la même façon via `PUT /api/client-groups/update?id=<id>`.

## Règles d'inscription automatique

Les profils décident de ce qu'un client reçoit ; les règles d'inscription décident quels clients reçoivent quel profil, sans que personne ait à toucher à l'interface d'administration. Une règle s'appuie sur ce que Bootimus sait déjà d'une machine dès son premier démarrage PXE : l'adresse MAC, l'inventaire matériel remonté par iPXE (fabricant, produit, numéro de série, UUID) et le firmware avec lequel elle a démarré. La première règle qui correspond, dans l'ordre de priorité, place le client dans un groupe de clients et un profil de déploiement, peut le marquer comme statique et peut lui donner un nom.

Les règles s'exécutent quand un client est découvert, puis à chaque remontée d'inventaire tant que le client n'est pas inscrit. Comme l'inventaire arrive avant la demande de menu du même démarrage, une machine toute neuve reçoit son profil, et avec lui une éventuelle action au premier démarrage, dès le tout premier démarrage.

### Ce que les règles touchent

Les règles n'agissent que sur les clients découverts qu'aucun humain n'a encore gérés : des clients non statiques, sans groupe, sans profil et sans règle précédemment appliquée. Même dans ce cas, chaque réglage n'est appliqué que là où le client n'a rien : un nom existant est conservé même si la règle a un modèle de nom. Une fois inscrit, un client n'est plus jamais réévalué, les modifications manuelles ultérieures restent donc en place. Désactiver ou supprimer une règle n'annule pas les inscriptions qu'elle a faites.

### Conditions

| Condition | Correspond quand |
|-----------|--------------|
| Préfixe MAC | La MAC du client commence par le préfixe ; les deux-points, les tirets et la casse sont ignorés, `aa:bb:cc`, `AA-BB-CC` et `aabbcc` sont donc équivalents |
| Le fabricant contient | Le fabricant de l'inventaire contient le texte, sans tenir compte de la casse |
| Le produit contient | Le produit de l'inventaire contient le texte, sans tenir compte de la casse |
| Le numéro de série correspond | Le numéro de série correspond à l'expression régulière Go |
| Préfixe UUID | L'UUID SMBIOS commence par le préfixe |
| Firmware | `bios`, `uefi` ou `arm64`, déduit de la plateforme et de l'architecture remontées par iPXE |

Toutes les conditions renseignées doivent être remplies. Une règle sans condition est refusée.

### Modèles de nom

Le modèle de nom s'applique aux clients sans nom et peut utiliser `{{MAC}}`, `{{MAC_SUFFIX}}` (les six derniers chiffres hexadécimaux), `{{SERIAL}}`, `{{PRODUCT}}`, `{{MANUFACTURER}}` et `{{HOSTNAME_SAFE}}`, c'est-à-dire le numéro de série, ou le suffixe MAC en l'absence de numéro de série, réduit à des lettres minuscules, des chiffres et des tirets pour pouvoir aussi servir de nom d'hôte. Les valeurs venant de la machine sont nettoyées avant usage : tout ce qui n'est pas une lettre, un chiffre, une espace ou l'un de `. _ + -` est remplacé, et chaque valeur est coupée à 64 caractères.

### Essayer les règles

Pendant la saisie, l'éditeur de règle indique à combien de clients existants les conditions correspondraient, avec les noms qu'ils recevraient, et signale ceux qui sont déjà gérés. **Apply to existing clients** exécute toutes les règles activées sur les clients découverts que rien n'a encore placés, par exemple après avoir importé des règles dans une installation qui a déjà un stock de machines inconnues. Chaque correspondance est journalisée, comptée sur la règle et envoyée comme événement webhook `client.auto_enrolled` quand cet événement est activé.

### Via l'API

```bash
# Créer une règle : les machines Dell en UEFI vont dans le groupe et le profil du labo, deviennent statiques et sont nommées d'après leur numéro de série
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"name":"lab-dell","priority":10,"enabled":true,"manufacturer_contains":"Dell","firmware":"uefi","client_group_id":1,"profile_id":1,"make_static":true,"name_pattern":"lab-{{HOSTNAME_SAFE}}"}' \
  http://localhost:8081/api/enrolment-rules

# Simulation sur les clients que Bootimus connaît déjà
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"manufacturer_contains":"Dell","firmware":"uefi","name_pattern":"lab-{{HOSTNAME_SAFE}}"}' \
  http://localhost:8081/api/enrolment-rules/test

# Inscrire le stock de clients découverts non gérés
curl -X POST -H "Authorization: Bearer $TOKEN" http://localhost:8081/api/enrolment-rules/apply
```
