# DICCIONARIO DE DATOS - USUARIO_ROL_CRUD

## Información General

- Título: Diccionario de Datos - USUARIO_ROL_CRUD
- Base de Datos: PostgreSQL
- Esquema: `historico_rol_usuario` en el DDL y en los scripts SQL; el esquema real de cada ambiente lo define la variable `USUARIO_ROL_PGschema` (el `example.env` trae `usuario_rol`)
- ORM: Beego ORM
- Framework: Beego
- Versión: 1.0
- Fecha: 2026-12-02
- Fuente: `database/scripts/*.sql` y `models/` (issue udistrital/sisifo_documentacion#927). La migración Go `20240626_001109_creacion_tablas.go` está vacía y no existe migración Go para `nombre_wso2`: el esquema se crea con los scripts SQL, y el inicial empieza con `DROP SCHEMA`.

Propósito del servicio: guardar qué personas (usuarios) tienen o tuvieron qué rol en cada sistema de información institucional, y durante qué periodo. Los datos personales no se guardan aquí: sólo el documento de identidad; el resto se consulta al servicio de terceros.

Modelo gráfico: `docs/usuarios y roles V6.1.drawio` (y `.png`). Difiere del DDL en varios puntos (ver Observaciones para el Product Owner): marca `documento` y `nombre_wso2` como no nulos, no marca `sistema_informacion_id` como no nulo, usa otros nombres de restricciones, incluye una FK `fk_rol_sistema_informacion` que la base no crea y su lista de roles está desactualizada. Este diccionario sigue el DDL.

Convenciones: el borrado es lógico (`activo = false`); los listados del CRUD no filtran por `activo`. Los listados paginan con `limit = 10` por defecto. `fecha_creacion` y `fecha_modificacion` los fija la aplicación en hora de Bogotá.

---

## Tablas

### usuario

Persona que tiene o ha tenido roles. Sólo guarda el documento de identidad; nombre y demás datos vienen del servicio de terceros.

| Campo | Tipo | Requerido | Descripción |
|-------|------|-----------|-------------|
| id | serial (PK) | Sí | Identificador autogenerado del usuario (`pk_usuario`) |
| documento | varchar(20) | No | Documento de identidad; es la llave de negocio con la que se consultan los periodos del usuario y con la que el MF lo busca en terceros. Al crear se rechazan documentos repetidos, incluidos los de usuarios inactivos (validación de aplicación: la base no tiene restricción UNIQUE y la actualización no la valida). Si no se envía se guarda vacío («») y no nulo |
| activo | boolean | Sí | Indica si el registro está activo; con `false` el MF lo muestra como «Eliminado» |
| fecha_creacion | timestamp | Sí | Fecha de creación del usuario (la actualización la conserva) |
| fecha_modificacion | timestamp | Sí | Fecha de la última modificación o eliminación lógica |

Relaciones: 1:N periodo_rol_usuario

---

### rol

Rol que una persona puede ejercer dentro de un sistema de información.

| Campo | Tipo | Requerido | Descripción |
|-------|------|-----------|-------------|
| id | serial (PK) | Sí | Identificador autogenerado del rol (`pk_rol`) |
| nombre | varchar(20) | Sí | Nombre del rol que muestra el MF (no es único) |
| nombre_wso2 | varchar(20) | No | Nombre con el que aparece registrado el rol en WSO2; el MF lo envía a autenticación al asignar o retirar el rol (no es único) |
| sistema_informacion_id | integer | Sí | ID del sistema de información al que pertenece el rol (catálogo del servicio de parámetros, sin FK). El MF de usuarios filtra por el valor configurado en su `environment` (6816) |
| activo | boolean | Sí | Indica si el registro está activo (eliminación lógica) |
| fecha_creacion | timestamp | Sí | Fecha de creación del rol |
| fecha_modificacion | timestamp | Sí | Fecha de la última modificación o eliminación lógica |

Campo paramétrico: sistema_informacion_id.

Relaciones: 1:N periodo_rol_usuario

---

### periodo_rol_usuario

Asignación de un rol a un usuario durante un periodo. Es el historial: se conserva cada asignación pasada. La base y la aplicación permiten tener a la vez varios periodos vigentes de roles distintos; al crear una asignación sólo se rechaza si el usuario ya tiene un periodo activo y no finalizado del mismo rol (esa validación no se hace en la actualización). El modelo gráfico plantea un solo rol a la vez (ver Observaciones para el Product Owner).

| Campo | Tipo | Requerido | Descripción |
|-------|------|-----------|-------------|
| id | serial (PK) | Sí | Identificador autogenerado del periodo (`pk_periodo_rol_usuario`) |
| usuario_id | integer (FK) | Sí | Usuario al que se le asigna el rol (`fk_periodo_rol_usuarios` → usuario.id) |
| rol_id | integer (FK) | Sí | Rol asignado (`fk_periodo_rol_roles` → rol.id) |
| fecha_inicio | date | Sí | Fecha desde la que el usuario ejerce el rol (formato `YYYY-MM-DD`, validado al crear y actualizar) |
| fecha_fin | date | No | Fecha hasta la que el rol está vigente (si el periodo está finalizado, fecha en que terminó). El CRUD admite que venga vacía o igual a `fecha_inicio`; si se envía debe tener formato `YYYY-MM-DD` y no ser anterior a `fecha_inicio`. El MF siempre la envía y exige que sea posterior a `fecha_inicio`. Ningún proceso del CRUD cierra el periodo al llegar esta fecha |
| finalizado | boolean | Sí | true cuando el rol se retiró del usuario (el MF lo marca al actualizar el estado a «Finalizado», después de retirar el rol en WSO2). El MF y las demás pantallas lo usan como estado Vigente/Finalizado: un periodo finalizado no impide una nueva asignación del mismo rol |
| activo | boolean | Sí | Indica si el registro está activo; con `false` el MF lo muestra como «Eliminado». Eliminar desde el MF sólo llama al DELETE del CRUD y no retira el rol en WSO2 |
| fecha_creacion | timestamp | Sí | Fecha de creación del registro |
| fecha_modificacion | timestamp | Sí | Fecha de la última modificación o eliminación lógica |

Relaciones: N:1 usuario, N:1 rol

---

## Relaciones

- usuario (1) → periodo_rol_usuario (N)
- rol (1) → periodo_rol_usuario (N)
- periodo_rol_usuario (N) → usuario (1)
- periodo_rol_usuario (N) → rol (1)

La relación usuario–rol es N:N y se resuelve con `periodo_rol_usuario`, que además guarda el periodo de vigencia.

---

## Observaciones para el Product Owner

| # | Tabla | Campo | Duda |
|---|-------|-------|------|
| 1 | periodo_rol_usuario | activo / finalizado / fecha_fin | El MF muestra «Eliminado» si `activo` es false, «Finalizado» si `finalizado` es true y «Vigente» en otro caso; el Excel y las pantallas de asignación de auditores usan sólo `finalizado`. `fecha_fin` no cambia ningún estado y no se mira al validar una nueva asignación. Si llega `fecha_fin` y nadie marca «Finalizado», el rol sigue vigente y bloquea reasignarlo. ¿Es lo esperado o debe cerrarse solo al vencer la fecha? |
| 2 | periodo_rol_usuario | usuario_id, rol_id | Al eliminar un usuario o un rol no se desactivan sus periodos. ¿Deben quedar vigentes? |
| 3 | periodo_rol_usuario | activo | Eliminar un periodo desde el MF sólo lo marca inactivo y no retira el rol en WSO2, a diferencia de «Finalizado». ¿Es lo esperado? Además, las pantallas de asignación de auditores sólo miran `finalizado`: si el servicio de periodos devolviera filas eliminadas, un auditor eliminado seguiría apareciendo como disponible (no se pudo confirmar porque el servicio está fuera de este repo) |
| 4 | periodo_rol_usuario | (un rol a la vez) | El modelo gráfico indica que el usuario llevaría un solo rol a la vez, pero el código sólo impide repetir el mismo rol. ¿Cuál es la regla? |
| 5 | rol | sistema_informacion_id | Es obligatorio en la base y en el DDL, pero el modelo gráfico no lo marca como obligatorio y muestra una FK `fk_rol_sistema_informacion` que la base no crea. ¿Hay roles transversales a varios sistemas y debe existir la FK o el id se valida sólo contra el servicio de parámetros? |
| 6 | rol | nombre / nombre_wso2 | Ambos admiten 20 caracteres y el rol `ASISTENTE_DEPENDENCIA` de los MF tiene 21 (`JEFE_CONTROL_INTERNO` tiene exactamente 20). ¿Es suficiente la longitud? ¿Qué convención siguen ambos campos (el MF usa `nombre` con espacios, p. ej. «AUDITOR EXPERTO», y los roles del token llevan guion bajo)? |
| 7 | usuario | documento | Es opcional en la base y obligatorio en el modelo gráfico. Al crear, un segundo usuario con documento vacío se rechaza (la validación de duplicados también compara vacíos) y la unicidad no distingue usuarios inactivos: un usuario dado de baja sigue ocupando su documento. ¿Debe obligarse el documento y crearse una restricción UNIQUE? |
| 8 | usuario, rol, periodo_rol_usuario | activo | El borrado es lógico (`activo = false`), pero las actualizaciones (PUT) vuelven a poner `activo = true`, por lo que un PUT reactiva un registro eliminado. Además el PUT reemplaza el registro completo: los campos que no se envíen (p. ej. `documento`, `nombre_wso2`) quedan vacíos, y en `rol` un PUT sin `sistema_informacion_id` falla. ¿Es el comportamiento esperado? |
| 9 | periodo_rol_usuario | fecha_fin | El comentario de la columna en la base dice «fecha en la que se le es designado el rol», pero el MF la usa como «vigente hasta». ¿Se corrige el comentario de la columna? |
