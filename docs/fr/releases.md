# Versions de l'application

Un mainteneur choisit la version et pousse son tag Git. Le workflow de release
valide la version, exécute la suite CI existante sur le commit tagué, puis
publie les binaires et les images Docker. Il ne publie rien tant qu'une
vérification obligatoire est en échec ou annulée.

## Préparer une version

1. Lance `make bump NEW_VERSION=0.1.81` (avec la version convenue). Cela met à
   jour `VERSION`, les versions des profils et le document d'API généré. Pour
   une version candidate, utilise par exemple `0.1.81-rc.1`.
2. Relis et fusionne le changement de version. Passe en revue les changements
   depuis la version précédente et prépare des notes de version concises.
3. Tague le commit fusionné, par exemple `git tag -a v0.1.81 -m 'Release v0.1.81'`,
   puis pousse uniquement ce tag : `git push origin v0.1.81`.
4. Surveille le workflow Release. Les deux jobs de publication attendent que le
   build et les tests Go, l'intégration OIDC, PostgreSQL, le PXE sous QEMU et
   les vérifications dans le navigateur réussissent.
5. Vérifie les fichiers et sommes de contrôle sur GitHub, les deux
   architectures Docker et les notes de version. Si une vérification échoue,
   diagnostique-la avant de relancer le job en échec.

Le tag doit correspondre exactement à `VERSION` une fois son `v` initial retiré.
Les versions suivent le format `X.Y.Z`, avec un suffixe de préversion SemVer
facultatif. Les métadonnées de build (`+...`) sont refusées, car elles ne sont
pas valides dans un tag Docker. Les tags sont limités à 128 caractères sans le
`v`.

## Versions stables et préversions

| Version | Release GitHub | Tags Docker |
| --- | --- | --- |
| `0.1.81` | Stable, marquée comme dernière | `0.1.81`, `latest` |
| `0.1.81-rc.1` | Préversion, pas marquée comme dernière | `0.1.81-rc.1` uniquement |

La même règle de tags Docker s'applique à `make docker-push` et à la cible
locale `make release`. Ces cibles locales publient directement ; elles ne
passent pas par la barrière de la CI GitHub. Utilise le workflow déclenché par
tag pour les versions normales.

Le workflow publie des binaires Linux et Windows pour amd64 et arm64,
`SHA256SUMS`, et des images Docker Linux pour les deux architectures. Les
publications tournent dans des jobs séparés, vérifie donc les deux : une release
GitHub réussie ne prouve pas que le push Docker a réussi. Les builds de
l'appliance et les déploiements du site web sont séparés.
