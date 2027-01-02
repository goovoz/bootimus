# Contraseñas del menú de arranque

La protección del menú no protege los propios archivos de imagen. Las descargas directas, los scripts de arranque alternativos y otros servicios de arranque quedan fuera de su alcance. Usa una red de aprovisionamiento de confianza: estas comprobaciones de contraseña no autentican DHCP, TFTP ni el arranque HTTP inicial.

## Requisitos

Habilita HTTPS en la administración y usa una build de iPXE con HTTPS, parámetros POST y formularios con contraseña enmascarada. El cargador debe confiar en el certificado HTTPS y validar la dirección del servidor. El antiguo conjunto `default` carece de estas funciones. El conjunto `secureboot-official` v2.0.0, sin modificar, admite la comprobación de contraseñas con la restricción de caracteres que se describe más abajo; para esa vía no hace falta una build personalizada. Prueba el funcionamiento del teclado en el hardware de destino antes del despliegue.

Usa una CA estable para la renovación habitual de certificados. Antes de cambiar la CA o un certificado autofirmado fijado, aprovisiona en los clientes la confianza antigua y la nueva, y elimina la antigua después de la migración. Esto solo obliga a recompilar cuando la confianza va embebida en un cargador personalizado; la confianza TLS aprovisionada en el firmware se actualiza por separado. No desactives la verificación TLS ni debilites los ajustes de cifrado del servidor. Las peticiones de contraseña van directamente al listener HTTPS de administración; este endpoint no admite la terminación TLS en un proxy inverso.

El cargador oficial firmado conserva su cadena de Secure Boot actual. La confianza HTTPS es independiente: puede usar la [confianza en CA públicas](https://ipxe.org/crypto) de iPXE, o una CA privada aprovisionada en la variable UEFI `TlsCaCertificate` del cliente, cuando sea compatible. El certificado debe cubrir la dirección de servidor configurada. Aprovisionar la confianza TLS no requiere cambiar las claves de firma de Secure Boot del firmware. Las builds personalizadas siguen siendo una alternativa para los despliegues que necesiten confianza embebida; para Secure Boot, esos binarios requieren que los firmes tú para tu despliegue.

La vía del cargador firmado se ha probado en QEMU con la confianza de firma de Microsoft de fábrica y una CA desechable añadida únicamente a `TlsCaCertificate`. La compatibilidad de teclado en UEFI físico y otros métodos de aprovisionamiento de confianza en firmware siguen sin verificar. Si un cargador no puede autenticarse, el arranque protegido falla; nunca recurre a una imagen sin protección.

## Restricción temporal de caracteres

Las contraseñas global y de imagen no deben contener `+`, `;` ni espacios ASCII. iPXE v2.0.0 no escapa los caracteres `+` literales en los envíos de formularios, así que el servidor los lee como espacios. Rechazar ambos impide que un `a+b` mal tecleado coincida con `a b`. iPXE tampoco escapa los puntos y coma, que el analizador de formularios de Go rechaza. El resto de signos de puntuación sigue permitido; pruébalos con la distribución de teclado del cliente. La [corrección upstream de la codificación del signo más](https://github.com/ipxe/ipxe/commit/081d235ae2ec99e3ef2b8b7847ee1930896e77cf) no resuelve el caso de los puntos y coma. Las restricciones solo se reconsiderarán cuando haya cargadores compatibles disponibles y probados.

La UI y la API rechazan los cambios de contraseña incompatibles sin alterar la protección existente. La autenticación también rechaza estos caracteres. Restablece cualquier contraseña que los contenga y que se configurara con una build de desarrollo anterior; los hashes almacenados no permiten saber si hace falta restablecerla. Dejar el campo en blanco conserva el hash existente, incluso si es incompatible. Sigue siendo posible quitar la contraseña.

## Establecer o quitar una contraseña

En **Boot Menu**, establece la contraseña global opcional. En las propiedades de una imagen, establece su contraseña de imagen, también opcional. Ambas están desactivadas por defecto. Deja un campo de contraseña en blanco para mantener su valor actual; marca **Quitar la contraseña del menú de arranque** (o **Remove the image password** en una imagen) para desactivar la protección. Para establecer una contraseña hay que abrir la interfaz admin por HTTPS.

- Se pide una contraseña global antes de entrar en el menú de arranque por red. El arranque local sigue disponible sin ella.
- La contraseña de imagen se pide cuando se selecciona esa imagen. Sin contraseña global, el menú se puede seguir recorriendo.
- Con ambas configuradas, desbloquear el menú no desbloquea la imagen.
- Las entradas por defecto, las imágenes de siguiente arranque y las selecciones de un perfil de despliegue pasan la misma comprobación de imagen. Cancelar o fallar la autenticación no consume una selección protegida de siguiente arranque.
- Al cancelar se vuelve al menú. Un fallo de autenticación o de TLS nunca arranca una imagen protegida. Cada dirección de origen tiene como máximo cinco intentos de contraseña por minuto.

Las contraseñas se guardan como hashes bcrypt y las APIs de lectura ordinarias nunca las devuelven ni se incluyen en los scripts de arranque. Un endpoint de sincronización HTTPS aparte, con autorización de administrador, entrega los verificadores a las réplicas. La longitud máxima es de 72 bytes. Prueba los signos de puntuación y tu distribución de teclado en clientes reales antes del despliegue.

Las peticiones de autenticación de imagen usan un token de menú de cinco minutos, limitado a la MAC del cliente y a la dirección de origen. Cambiar la contraseña global o reiniciar el servidor lo invalida. Las direcciones MAC no identifican de forma fiable a un dispositivo. Usa **Lock network-boot menu** para salir del menú o para volver a autenticarte cuando haya caducado; la caducidad no oculta un menú que ya está en pantalla.

Las comprobaciones se aplican a las imágenes ISO y al menú global de arranque por red. No hay contraseñas propias para herramientas, targets SAN, trabajos de imágenes de disco ni imágenes de nodo de Kubernetes; la contraseña global cubre la entrada a esas vías de arranque, salvo en el caso de un trabajo de imagen de disco que ya hayas configurado para un cliente y de los [equipos de Kubernetes](kubernetes.md#con-contraseña-en-el-menú-de-arranque) que hayas elegido.

## Probar una contraseña sin un cliente

El emulador de la página **Boot Menu** ejecuta el menú real de un cliente, incluidas sus peticiones de contraseña. Los administradores pueden teclear una contraseña allí y ver el resultado que obtiene un cliente, sin que se registre un arranque, se consuma una acción de siguiente arranque ni se cuenten los intentos de ningún cliente. No puede decirte si el cargador de un cliente confía en el certificado ni si su teclado escribe los caracteres que esperas. Consulta [Previsualizar el menú de arranque de un cliente](clients.md#previsualizar-el-menú-de-arranque-de-un-cliente).

## Arranque local con el menú bloqueado

En **Boot Menu**, activa **Disco local por defecto en el menú bloqueado** para que el arranque local quede seleccionado antes de autenticarse. Pon en **Tiempo de espera del menú bloqueado (segundos)** un valor de 1 a 86400 para arrancar automáticamente del disco local, o 0 para esperar indefinidamente. Cualquier tecla detiene la cuenta atrás; al volver al menú bloqueado empieza una nueva. Ambos ajustes son independientes de la entrada por defecto y del tiempo de espera del menú desbloqueado. Las instalaciones existentes mantienen el comportamiento anterior hasta que se activen.

Una [imagen de siguiente arranque, un trabajo de imagen de disco o una imagen de nodo](#siguiente-arranque-con-el-menú-bloqueado) que hayas configurado para un cliente arranca antes de esta cuenta atrás. Los perfiles de despliegue no se saltan la contraseña ni se consumen con el arranque local. En BIOS, el arranque local prueba el disco `0x80`; en UEFI, vuelve al orden de arranque del firmware. Comprueba que el firmware tenga una entrada de disco local detrás de PXE para evitar un bucle de arranque por red.

`PUT /api/theme` también acepta `locked_menu_local_boot` y `locked_menu_timeout`. Los campos omitidos conservan sus valores actuales. Las réplicas sincronizan ambos ajustes.

## Siguiente arranque con el menú bloqueado

Cuando configuras para un cliente una imagen de siguiente arranque o un trabajo de imagen de disco, este arranca incluso con el menú bloqueado, de modo que puedes trabajar en una máquina a distancia sin que nadie tenga que teclear la contraseña. Solo se ejecuta esa acción. El resto del menú sigue bloqueado, y la imagen de siguiente arranque se consume como siempre.

Lo mismo ocurre con las máquinas que elegiste para [Sidero Omni o añadiste a un clúster](kubernetes.md): arrancan su imagen de nodo con el menú bloqueado. Después reciben el menú bloqueado como cualquier otro cliente. Para las máquinas que nadie atiende, usa el [arranque local con el menú bloqueado](#arranque-local-con-el-menú-bloqueado) o pon el disco en primer lugar en el orden de arranque del firmware.

Estos elementos siguen esperando a que alguien desbloquee el menú:

- Las imágenes con contraseña propia, porque una máquina desatendida se quedaría parada en la petición de contraseña
- Los targets SAN, porque su script de arranque puede contener contraseñas de almacenamiento

Bootimus reconoce al cliente por su dirección MAC, que otra máquina de la red podría copiar. Si eso te importa, pon una contraseña a la imagen. Las imágenes de nodo no tienen contraseña; la [guía de Kubernetes](kubernetes.md#mantener-el-enlace-en-secreto) indica durante cuánto tiempo se entregan.

## Imágenes en el menú bloqueado

En **Images → Properties**, activa **Show on locked boot menu** para un quiosco u otra imagen que deba poder elegirse antes de la contraseña global. La opción está desactivada por defecto y solo se salta la contraseña global del menú. La contraseña propia de la imagen sigue aplicándose; no la configures si quieres arrancar sin contraseña. La imagen también debe estar habilitada y ser visible para ese cliente según sus reglas habituales de imágenes públicas, asignaciones, grupo o perfil.

Las excepciones aparecen junto al arranque local en el menú bloqueado. Nunca desbloquean la shell, las herramientas ni otras imágenes, y no ejecutan automáticamente las acciones de un perfil. Cada selección vuelve a comprobar los permisos actuales. Cancelar la petición de contraseña de una imagen devuelve al menú bloqueado; solo una selección correcta consume la acción de siguiente arranque correspondiente.

Las réplicas copian la marca de excepción y revocan una retirada que hayan observado aunque falle la sincronización de los verificadores de contraseña. Actualiza las réplicas antes de usar excepciones. Esto sigue siendo una protección del menú en una red de aprovisionamiento de confianza, no un control de acceso a las descargas directas.

## API

`PUT /api/theme` y `PUT /api/images?filename=...` aceptan `boot_password`. Omítelo para conservar la contraseña, envía una cadena no vacía para establecerla, o `""` para quitarla. Las respuestas contienen `boot_password_required` y un `boot_password_revision` opaco, nunca la contraseña ni el hash. La revisión cambia cada vez que se establece o se quita la contraseña. Modificar directamente cualquiera de los dos campos de estado no tiene ningún efecto.

Los clientes de arranque envían cuerpos POST codificados como URL a `/boot-auth` en el puerto HTTPS de administración. Las contraseñas y los tokens de sesión del menú no deben aparecer en las URLs. Este endpoint no concede ninguna sesión de administrador ni acceso a la API.

`PUT /api/images?filename=...` también acepta el booleano `boot_menu_exempt`; omítelo para conservar el valor actual. `GET /boot-menu-image?mac=...&image=...`, en el puerto HTTP de arranque, sirve únicamente las imágenes expresamente exentas y visibles para el cliente. Las imágenes con contraseña propia se siguen autenticando por HTTPS.

## Réplicas

Actualiza todas las réplicas antes de activar la protección en el primario. Da a cada réplica un token de API con alcance de administrador, una conexión HTTPS de confianza con el primario y su propio certificado HTTPS de administración en el que confíen sus clientes de arranque. La réplica copia los verificadores a través del endpoint de sincronización restringido y comprueba cada uno contra la política de la imagen o del menú correspondiente antes de guardarlo. Una sede puede desbloquear su última protección sincronizada mientras el primario no sea accesible. Si observa una política protegida más reciente sin un verificador que corresponda, ese arranque queda bloqueado hasta que se complete una sincronización. Quitar una contraseña también espera a una sincronización correcta. Consulta [despliegues multi-sitio](multi-site.md) para ver la configuración y el comportamiento ante fallos.
