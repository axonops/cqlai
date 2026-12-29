<div align="center">
  <img src="./assets/cqlai-logo.svg" alt="CQLAI Logo" width="400">

  # CQLAI - Shell Moderno de Cassandra® CQL

  [![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
  [![Go Version](https://img.shields.io/github/go-mod/go-version/axonops/cqlai)](https://golang.org/)
  [![GitHub Issues](https://img.shields.io/github/issues/axonops/cqlai)](https://github.com/axonops/cqlai/issues)
  [![GitHub Discussions](https://img.shields.io/github/discussions/axonops/cqlai)](https://github.com/axonops/cqlai/discussions)
  [![GitHub Stars](https://img.shields.io/github/stars/axonops/cqlai)](https://github.com/axonops/cqlai/stargazers)
</div>

**CQLAI** es un terminal interactivo rápido y portátil para Cassandra (CQL), construido en Go. Proporciona una alternativa moderna y fácil de usar a `cqlsh` con una interfaz de terminal avanzada, análisis de comandos del lado del cliente y funciones de productividad mejoradas.

**Las funciones de IA son completamente opcionales** - CQLAI funciona perfectamente como un shell CQL independiente sin ninguna configuración de IA o claves API.

**Servidor MCP integrado** - `cqlai mcp` permite que un asistente de IA como Claude Code lea tu clúster a través del [Model Context Protocol](https://modelcontextprotocol.io). Nunca cambia datos ni esquema: un cambio se propone para que lo ejecutes tú. Ver [Servidor MCP](#servidor-mcp).

<div align="center">
  <video src="https://github.com/user-attachments/assets/334bd302-3152-4f48-9d2d-ed617e8d86d3" controls width="100%" style="max-width: 800px;">
    Your browser does not support the video tag.
  </video>
</div>

<div align="center">
  <img src="./assets/cqlai-mcp.png" alt="Un asistente de IA listando los keyspaces de un clúster a través de cqlai mcp" width="100%" style="max-width: 800px;">
</div>

<div align="center">

### 100% Gratis y de Código Abierto
**Sin costos ocultos • Sin niveles premium • Sin claves de licencia**

Desarrollo impulsado por la comunidad con total transparencia

</div>

El comando cqlsh original en el proyecto [Apache Cassandra](https://cassandra.apache.org/) está escrito en Python, lo que requiere que Python esté instalado en el sistema. cqlai está compilado en un único binario ejecutable, sin requerir dependencias externas. Este proyecto proporciona binarios para las siguientes plataformas:

- Linux x86-64
- macOS x86-64
- Windows x86-64
- Linux aarch64
- macOS arm64


Está construido con [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles), y [Lip Gloss](https://github.com/charmbracelet/lipgloss) para la hermosa interfaz de terminal. Un gran reconocimiento al equipo del driver gocql de Cassandra por implementar las últimas funcionalidades de Cassandra [gocql](https://github.com/apache/cassandra-gocql-driver)

---

## Tabla de Contenidos

- [Estado del Proyecto](#estado-del-proyecto)
- [Características](#características)
- [Instalación](#instalación)
- [Uso](#uso)
  - [Modo Interactivo](#modo-interactivo)
  - [Opciones de Línea de Comandos](#opciones-de-línea-de-comandos)
  - [Ejemplos de Modo Batch](#ejemplos-de-modo-batch)
  - [Comandos Básicos](#comandos-básicos)
  - [Atajos de Teclado](#atajos-de-teclado)
  - [Autocompletado con Tabulador](#autocompletado-con-tabulador)
- [Comandos Disponibles](#comandos-disponibles)
  - [Comandos CQL](#comandos-cql)
  - [Meta-Comandos](#meta-comandos)
  - [Comandos de IA](#comandos-de-ia)
- [Configuración](#configuración)
  - [Precedencia de Configuración](#precedencia-de-configuración)
  - [Compatibilidad con CQLSHRC](#compatibilidad-con-cqlshrc)
  - [Configuración JSON de CQLAI](#configuración-json-de-cqlai)
  - [Configuración de Proveedor de IA](#configuración-de-proveedor-de-ia)
    - [OpenAI](#openai-gpt-6)
    - [Anthropic](#anthropic-claude-3)
    - [Google Gemini](#google-gemini)
    - [Synthetic](#synthetic-múltiples-modelos-de-código-abierto)
    - [Ollama](#ollama-modelos-locales)
    - [OpenRouter](#openrouter-múltiples-modelos)
    - [Proveedor Mock](#proveedor-mock-para-pruebas)
- [Generación de Consultas Potenciada por IA](#generación-de-consultas-potenciada-por-ia)
- [Servidor MCP](#servidor-mcp)
- [Soporte de Apache Parquet](#soporte-de-apache-parquet)
- [Limitaciones Conocidas](#limitaciones-conocidas)
- [Desarrollo](#desarrollo)
- [Stack Tecnológico](#stack-tecnológico)
- [Agradecimientos](#agradecimientos)
- [Comunidad y Soporte](#comunidad-y-soporte)
- [Licencia](#licencia)
- [Avisos Legales](#avisos-legales)

---

## Estado del Proyecto

**CQLAI está listo para producción** y se utiliza activamente en entornos de desarrollo, pruebas y producción con clústeres de Cassandra. La herramienta proporciona una alternativa completa y estable a `cqlsh` con características y rendimiento mejorados.

### Lo que Funciona
- Todas las operaciones y consultas CQL principales
- Soporte completo de meta-comandos (`DESCRIBE`, `SHOW`, `CONSISTENCY`, etc.)
- Análisis de comandos del lado del cliente (ligero, sin dependencia de ANTLR)
- Importación/exportación de datos con `COPY TO/FROM` (formatos CSV y Parquet)
- Conexiones SSL/TLS y autenticación
- Tipos Definidos por el Usuario (UDTs) y tipos de datos complejos
- Modo batch para scripting y automatización
- Soporte de formato Apache Parquet para intercambio eficiente de datos
- Autocompletado que construye la sentencia entera - propiedades de tabla, todos los `CREATE` y DML - e indica qué escribir donde un nombre no se puede consultar
- Navegador de esquema (`F3`): los keyspaces y las tablas del clúster con sus definiciones, que detecta un cambio hecho en otra ventana
- Conexiones guardadas: CQLAI arranca sin clúster y se conecta a una con nombre desde el menú `FILE`
- Una ventana `PREFERENCES` que edita `cqlai.json` desde el propio shell
- Ratón en todas partes: pestañas y ajustes clicables, arrastrar para seleccionar y copiar, y un menú `FILE`
- Un servidor MCP (`cqlai mcp`) que permite a un asistente de IA leer el clúster, con los permisos que definas, sin cambiar datos ni esquema
- **Opcional**: IA que escribe CQL en lenguaje natural, lee una traza de consulta y revisa la definición de una tabla ([OpenAI](https://openai.com/), [Anthropic](https://www.anthropic.com/), [Google Gemini](https://ai.google.dev/), [Ollama](https://ollama.ai/), [OpenRouter](https://openrouter.ai/))

Te animamos a **probar CQLAI hoy** y ayudar a dar forma a su desarrollo. Tu retroalimentación y contribuciones son invaluables para hacer de este el mejor shell CQL para la comunidad de Cassandra. Por favor [reporta problemas](https://github.com/axonops/cqlai/issues) o [contribuye](https://github.com/axonops/cqlai/pulls).

---

## Características

- **Shell CQL Interactivo:** Ejecuta cualquier consulta CQL que tu clúster de Cassandra soporte.
- **Interfaz de Terminal Enriquecida:**
    - Una aplicación de terminal de múltiples capas y pantalla completa con búfer de pantalla alternativo (preserva el historial del terminal).
    - Tabla virtualizada y desplazable para resultados con carga automática de datos, previniendo sobrecarga de memoria en consultas grandes.
    - Modos de navegación avanzados con atajos de teclado estilo vim.
    - Soporte completo de ratón incluyendo desplazamiento con rueda y selección de texto.
    - Barra de estado/pie de página fija mostrando detalles de conexión, latencia de consulta y estado de sesión (consistencia, trazado).
    - Superposiciones modales para historial, ayuda y autocompletado de comandos.
- **Soporte de Apache Parquet:**
    - Formato de datos columnar de alto rendimiento para flujos de trabajo de análisis y aprendizaje automático.
    - Exporta tablas de Cassandra a archivos Parquet con el comando `COPY TO`.
    - Importa archivos Parquet a Cassandra con inferencia automática de esquema.
    - Conjuntos de datos particionados con estructuras de directorios estilo Hive.
    - Columnas virtuales TimeUUID / timestamp para particionamiento inteligente basado en tiempo.
    - Soporte para todos los tipos de datos de Cassandra incluyendo UDTs, colecciones y vectores.
- **Generación de Consultas Potenciada por IA (Opcional):**
    - Conversión de lenguaje natural a CQL usando proveedores de IA ([OpenAI](https://openai.com/), [Anthropic](https://www.anthropic.com/), [Google Gemini](https://ai.google.dev/), [Synthetic](https://synthetic.new/)).
    - Generación de consultas con conciencia de esquema y contexto automático.
    - Vista previa segura y confirmación antes de la ejecución. La ventana con el CQL generado se abre en `Edit`, que pone la sentencia en el prompt para leerla: `Enter` solo nunca la ejecuta.
    - Soporte para operaciones complejas incluyendo DDL y DML.
    - **Requiere configuración de clave API** - no necesaria para la funcionalidad principal.
- **Configuración:**
    - Configuración simple mediante `cqlai.json` en el directorio actual o `~/.cassandra/cqlai.json`, junto a `cqlshrc`.
    - Soporte para conexiones SSL/TLS con autenticación por certificado.
- **Binario Único:** Distribuido como un único binario estático sin dependencias externas. Inicio rápido y huella pequeña.

## Instalación

Puedes instalar `cqlai` de varias maneras. Para instrucciones detalladas incluyendo gestores de paquetes (APT, YUM) y Docker, consulta la [Guía de Instalación](docs/INSTALLATION.md).

### Binarios Precompilados

Descarga el binario apropiado para tu sistema operativo y arquitectura desde la página de [**Releases**](https://github.com/axonops/cqlai/releases).


### Usando Go

```bash
go install github.com/axonops/cqlai/cmd/cqlai@latest
```

### Desde el Código Fuente

```bash
git clone https://github.com/axonops/cqlai.git
cd cqlai
go build -o cqlai cmd/cqlai/main.go
```

### Usando Docker

```bash
# Construir la imagen
docker build -t cqlai .

# Ejecutar el contenedor
docker run -it --rm --name cqlai-session cqlai --host tu-host-cassandra
```

## Uso

### Modo Interactivo

Conectar a un host de Cassandra:
```bash
# Con contraseña en línea de comandos (no recomendado - visible en ps)
cqlai --host 127.0.0.1 --port 9042 --username cassandra --password cassandra

# Con solicitud de contraseña (seguro - contraseña oculta)
cqlai --host 127.0.0.1 --port 9042 -u cassandra
# Password: [entrada oculta]

# Usando variable de entorno (seguro para scripts/contenedores)
export CQLAI_PASSWORD=cassandra
cqlai --host 127.0.0.1 -u cassandra
```

O usa un archivo de configuración:
```bash
# Crear configuración desde el ejemplo
cp cqlai.json.example cqlai.json
# Editar cqlai.json con tu configuración, luego ejecuta:
cqlai
```

### Opciones de Línea de Comandos

```bash
cqlai [opciones]
```

#### Opciones de Conexión
| Opción | Corta | Descripción |
|--------|-------|-------------|
| `--host <host>` | | Host de Cassandra (sobrescribe config) |
| `--port <puerto>` | | Puerto de Cassandra (sobrescribe config) |
| `--keyspace <keyspace>` | `-k` | Keyspace predeterminado (sobrescribe config) |
| `--username <usuario>` | `-u` | Usuario para autenticación |
| `--password <contraseña>` | `-p` | Contraseña para autenticación* |
| `--vault-path <ruta>` | | Lee el usuario y la contraseña de Vault u OpenBao, p. ej. `database/creds/myrole` (ver abajo) |
| `--no-confirm` | | Desactivar confirmaciones para comandos destructivos (DROP, DELETE, TRUNCATE) |
| `--connect-timeout <segundos>` | | Tiempo de espera de conexión (predeterminado: 10) |
| `--request-timeout <segundos>` | | Tiempo de espera de petición (predeterminado: 10) |
| `--debug` | | Habilitar registro de depuración. Las contraseñas - en `cqlshrc`, y en `CREATE`/`ALTER ROLE` - se escriben como `***` |

*\*Nota: La contraseña puede proporcionarse de tres maneras:*
1. *Línea de comandos con `-p` (no recomendado - visible en la lista de procesos)*
2. *Solicitud interactiva cuando se usa `-u` sin `-p` (recomendado)*
3. *Variable de entorno `CQLAI_PASSWORD` (bueno para automatización)*

#### Credenciales de Vault u OpenBao

Con el motor de secretos de bases de datos, cqlai puede obtener credenciales
de corta duración en lugar de usar una contraseña guardada:

```bash
export BAO_ADDR=https://openbao.example.com:8200   # o VAULT_ADDR
export BAO_TOKEN=$(bao login -method=oidc -field=token) # o VAULT_TOKEN
cqlai --vault-path database/creds/reader cassandra.example.com
```

cqlai lee la ruta una vez antes de conectar, y su usuario y contraseña
sustituyen a `-u`/`-p`, y no se pide contraseña. El lease se revoca al salir,
también con `kill` o al colgar la terminal; si el token no tiene permiso para
revocarlo, o cqlai muere con `SIGKILL`, el lease caduca con su TTL. cqlai no
renueva el lease: cuando caduca, Vault elimina el usuario y la sesión deja de
poder usarse.

| Variable | Uso |
|---|---|
| `BAO_ADDR` / `VAULT_ADDR` | Dirección del servidor (obligatoria) |
| `BAO_TOKEN` / `VAULT_TOKEN` | Token; si no está, se usa `~/.vault-token` |
| `BAO_CACERT` / `VAULT_CACERT` | Certificado de la CA para el TLS del servidor |
| `BAO_NAMESPACE` / `VAULT_NAMESPACE` | Namespace (Vault Enterprise) |

Si están las dos, gana la variable `BAO_`.

La ruta también se puede indicar con `CQLAI_VAULT_PATH`, o como `vaultPath` en
`cqlai.json`, en la raíz o en una conexión guardada.

#### Opciones de Modo Batch
| Opción | Corta | Descripción |
|--------|-------|-------------|
| `--execute <declaración>` | `-e` | Ejecutar declaración CQL y salir |
| `--file <archivo>` | `-f` | Ejecutar CQL desde archivo y salir |
| `--format <formato>` | | Formato de salida: ascii, json, csv, table |
| `--output <path>` | | Escribir la salida del modo batch en un archivo nuevo en vez de stdout |
| `--no-header` | | No mostrar encabezados de columna (CSV) |
| `--field-separator <sep>` | | Separador de campos para CSV (predeterminado: ,) |
| `--page-size <n>` | | Filas por lote (predeterminado: 100) |

#### Opciones Generales
| Opción | Corta | Descripción |
|--------|-------|-------------|
| `--config-file <ruta>` | | Ruta al archivo de configuración (sobrescribe ubicaciones predeterminadas) |
| `--help` | `-h` | Mostrar mensaje de ayuda |
| `--version` | `-v` | Imprimir versión y salir |

### Ejemplos de Modo Batch

Ejecutar declaraciones CQL de forma no interactiva (compatible con cqlsh):

```bash
# Ejecutar una sola declaración
cqlai -e "SELECT * FROM system_schema.keyspaces;"

# Ejecutar desde un archivo
cqlai -f script.cql

# Entrada por tubería
echo "SELECT * FROM users;" | cqlai

# Controlar formato de salida
cqlai -e "SELECT * FROM users;" --format json
cqlai -e "SELECT * FROM users;" --format csv --no-header

# Controlar tamaño de paginación
cqlai -e "SELECT * FROM large_table;" --page-size 50
```

Una sentencia que falla detiene la ejecución con un código de salida distinto
de cero: un error de Cassandra, y también uno que rechaza el propio CQLAI, como
una orden mal escrita o un `DESCRIBE` de una tabla que no existe. Un archivo o
una entrada por tubería se divide en sentencias igual que la shell divide lo
que escribes: un punto y coma dentro de una cadena o de un comentario no
termina una sentencia, y un `BEGIN BATCH` termina en `APPLY BATCH;`.

### Comandos Básicos

- **Ejecutar CQL:** Escribe cualquier declaración CQL y presiona Enter.
- **Meta-Comandos:**
  ```sql
  DESCRIBE KEYSPACES;
  USE mi_keyspace;
  DESCRIBE TABLES;
  CONSISTENCY QUORUM;
  TRACING ON;
  PAGING 50;
  EXPAND ON;  -- Modo de salida vertical
  SOURCE 'script.cql';  -- Ejecutar script CQL
  ```
  `USE MyKs;` selecciona `myks`. Para conservar las mayúsculas, usa `USE "MyKs";`.
- **Generación de Consultas Potenciada por IA:**
  ```sql
  .ai ¿Qué keyspaces hay?
  .ai ¿Qué columnas tiene la tabla users?
  .ai crear una tabla para almacenar inventario de productos
  .ai eliminar pedidos de más de 1 año de la tabla orders
  ```

### Atajos de Teclado

#### Navegación y Control
| Atajo | Acción | Alternativa macOS |
|----------|--------|-------------------|
| `↑`/`↓` | Navegar historial de comandos | Igual |
| `Ctrl+P`/`Ctrl+N` | Anterior/Siguiente en historial de comandos | Igual |
| `Alt+N` | Mover a siguiente línea en historial | `Option+N` |
| `Tab` | Autocompletar comandos y nombres de tablas/keyspaces | Igual |
| `Ctrl+C` | Limpiar entrada / Cancelar paginación / Cancelar operación (dos veces para salir) | `⌘+C` o `Ctrl+C` |
| `Ctrl+D` | Salir de la aplicación | `⌘+D` o `Ctrl+D` |
| `Ctrl+Q` | Salir, preguntando antes - igual que `FILE > QUIT` | `Ctrl+Q` (no `⌘+Q`, que cierra el propio terminal) |
| `Ctrl+R` | Buscar en historial de comandos | `⌘+R` o `Ctrl+R` |
| `Esc` | Activar/desactivar modo de navegación / Cancelar paginación / Cerrar modales | Igual |
| `Enter` | Ejecutar comando / Cargar siguiente página (durante paginación) | Igual |

#### Edición de Texto
| Atajo | Acción | Alternativa macOS |
|----------|--------|-------------------|
| `Ctrl+A` | Saltar al inicio de la línea | Igual |
| `Ctrl+E` | Saltar al final de la línea | Igual |
| `Ctrl+Izq`/`Ctrl+Der` | Saltar por palabra (o 20 caracteres) | Igual |
| `PgUp`/`PgDn` (en entrada) | Página izq/der en consultas largas | `Fn+↑`/`Fn+↓` |
| `Ctrl+K` | Cortar desde el cursor hasta el final de la línea | Igual |
| `Ctrl+U` | Cortar desde el inicio hasta el cursor | Igual |
| `Ctrl+W` | Cortar palabra hacia atrás | Igual |
| `Alt+D` | Eliminar palabra hacia adelante | `Option+D` |
| `Ctrl+Y` | Pegar texto cortado previamente | Igual |

#### Cambio de Vista

Las pestañas se leen de izquierda a derecha, y las teclas siguen el mismo orden.

| Atajo | Acción |
|----------|--------|
| `F2` | Consola: lo que escribiste y lo que respondió |
| `F3` | Esquema: los keyspaces y las tablas, con sus definiciones |
| `F4` | Resultados: la última consulta, en el formato de `OUTPUT` |
| `F5` | Trazas: la otra pestaña de `RESULTS`, cuando el trazado está habilitado |
| `F6` | Chat: la conversación con la IA |

#### El menú FILE

`FILE` (Alt+F), en la línea de pestañas, reúne lo que trabaja con ficheros:

```
╭──────────────╮
│ SAVE RESULTS │
│ SOURCE       │
│ COPY TO      │
│ COPY FROM    │
│──────────────│
│ AUTOSAVE     │
│ PREFERENCES  │
│──────────────│
│ QUIT         │
╰──────────────╯
```

`SAVE RESULTS` escribe lo que hay en pantalla. `AUTOSAVE` guarda cada consulta a
partir de ese momento. `SOURCE` ejecuta el CQL de un fichero, y `COPY TO`/`COPY
FROM` mueven una tabla entera. Bajo la primera línea, `PREFERENCES` edita los
ajustes con los que arranca CQLAI; bajo la segunda, `QUIT` sale, preguntando
antes.

Las ventanas que piden una ruta abren un explorador de ficheros en tu directorio
personal. Tab completa, `..` sube un nivel, y la rueda desplaza la lista.

El campo `File` de `COPY TO` y `COPY FROM` también acepta una carpeta, para un
conjunto de datos Parquet particionado. `COPY TO` necesita `FORMAT` con el valor
`parquet` y una `PARTITION`, como `event_id.year,event_id.month`; `COPY FROM`
solo necesita el `FORMAT`. Una carpeta no tiene extensión de la que deducir el
formato.

#### El explorador de esquema

`SCHEMA` (F3) muestra los keyspaces y las tablas del clúster como un árbol a la
izquierda, y la definición de lo seleccionado a la derecha. Al pulsar sobre un
keyspace se muestra su definición y se despliega; al pulsar de nuevo se pliega.
Al pulsar sobre una tabla se muestra su `CREATE TABLE`.

Un keyspace desplegado tiene un grupo por cada tipo de objeto que contiene:
tablas, vistas materializadas, índices, tipos, funciones, agregados y
disparadores, con cuántos hay de cada uno. Un tipo del que no hay ninguno no
aparece. Las tablas están desplegadas, así que siguen donde estaban; los demás
grupos se despliegan igual que un keyspace. Al seleccionar un objeto se
muestra su sentencia `CREATE`, tal como la da `DESCRIBE`. El panel de un grupo
lista lo que contiene.

Una definición más ancha que su panel se desplaza en horizontal: `Alt+←`/`Alt+→`,
el desplazamiento lateral del trackpad, o la rueda con `Shift` pulsado. `←` y `→`
solos siguen abriendo y cerrando el árbol.

```
▾ shop
  ▾ Tables (2)
      customers
      orders
  ▸ Materialized views (1)
  ▸ Indexes (2)
  ▸ Types (1)
  ▸ Functions (1)
  ▸ Aggregates (1)
```

Las flechas recorren el árbol (derecha despliega, izquierda pliega) y la rueda
desplaza el panel que esté bajo el puntero. Lo demás sigue yendo al prompt, así
que puedes escribir una consulta mientras miras la tabla de la que trata.

El encabezado sobre el árbol es un filtro. Pulsa `Arriba` desde la primera fila del
árbol, `/` con el prompt vacío, o haz clic en el encabezado, y escribe: el árbol muestra solo los keyspaces y las
tablas cuyo nombre contiene lo escrito, sin distinguir mayúsculas. Una tabla se
muestra bajo su keyspace, sin tener que desplegarlo antes. Se selecciona la
primera coincidencia. `Abajo` o `Enter` vuelve al árbol, devuelve el teclado al
prompt y mantiene el filtro; `Esc` lo borra y
vuelve a mostrar el árbol entero, con lo encontrado aún seleccionado.

#### Desplazamiento y Navegación de Tabla
| Atajo | Acción | Alternativa macOS |
|----------|--------|-------------------|
| `PgUp`/`PgDn` | Desplazar vista por página / Cargar más datos cuando esté disponible | `Fn+↑`/`Fn+↓` |
| `Espacio` | Cargar siguiente página cuando haya más datos disponibles | Igual |
| `Enter` (entrada vacía) | Cargar siguiente página cuando haya más datos disponibles | Igual |
| `Alt+↑`/`Alt+↓` | Desplazar vista por una sola fila (respeta límites de fila) | `Option+↑`/`Option+↓` |
| `Alt+←`/`Alt+→` | Desplazar en horizontal (tablas anchas, y una definición ancha en `SCHEMA`) | `Option+←`/`Option+→` |
| `↑`/`↓` | Desplazan los resultados en las vistas de tabla y traza. En la vista normal recorren el historial de comandos; `Ctrl+P` recupera el historial desde cualquier vista | Igual |

#### Modo de Navegación (Vistas de Tabla/Trazas)
Presiona `Esc` para activar/desactivar el modo de navegación cuando veas tablas o trazas.

| Atajo | Acción en Modo de Navegación |
|----------|---------------------------|
| `j` / `k` | Desplazar abajo/arriba por una sola línea |
| `d` / `u` | Desplazar abajo/arriba por media página |
| `g` / `G` | Saltar al inicio/final de resultados |
| `<` / `>` | Desplazar izq/der por 10 columnas |
| `{` / `}` | Desplazar izq/der por 50 columnas |
| `0` / `$` | Saltar a primera/última columna |
| `Esc` | Salir del modo de navegación / Cancelar paginación si está activa |

#### Soporte de Ratón
cqlai deja los botones del ratón a tu terminal, así que seleccionar texto, pegar
con el botón derecho y pegar con el botón central funcionan igual que en cualquier
otro programa. No hace falta ninguna tecla modificadora.

La rueda llega a través del modo de desplazamiento alternativo, en el que el
terminal convierte los giros de la rueda en pulsaciones de `↑`/`↓`. Es decir, la
rueda desplaza lo mismo que `↑` y `↓`: los resultados en la vista de tabla, la
traza en la vista de traza y la conversación en la vista de IA.

| Acción | Función |
|--------|----------|
| Rueda del Ratón | Desplazamiento vertical con carga automática de datos |
| Clic+Arrastre | Seleccionar texto (la selección propia de tu terminal) |
| Clic Derecho | Pegar (si tu terminal lo tiene asignado así) |
| Clic del Medio | Pegar desde el búfer de selección (Linux/Unix) |

Para desplazar en horizontal tablas anchas, y una definición ancha en `SCHEMA`,
usa `Alt+←`/`Alt+→`, el desplazamiento lateral del trackpad, o la rueda con
`Shift` pulsado. En modo navegación también sirven `<` y `>`. La rueda necesita
el ratón activado, que lo está salvo que se haya usado `MOUSE OFF`.

**Nota para Usuarios de macOS:**
- La mayoría de atajos `Ctrl` funcionan tal cual en macOS, pero también puedes usar la tecla `⌘` (Comando) como alternativa
- La tecla `Alt` está etiquetada como `Option` en los teclados Mac
- Por defecto macOS usa `Option` para escribir caracteres especiales, así que `Option+F`
  escribe `ƒ` en lugar de enviar `Alt+F`. CQLAI lee `ƒ`, `˙`, `∂` y `∫` como `Alt+F`,
  `Alt+H`, `Alt+D` y `Alt+B`, así que esos cuatro funcionan sin ningún ajuste. `å` no se
  toca, porque es una letra en danés, noruego y sueco, así que `Option+A` no abre la IA.
- Para todos los atajos con `Alt`, haga que `Option` envíe `Alt` (Meta) en su terminal:
  - iTerm2: Settings > Profiles > Keys > Left Option key: `Esc+`
  - Terminal.app: Settings > Profiles > Keyboard > Use Option as Meta key
  - Ghostty: `macos-option-as-alt = true`
- Las teclas de función (F1-F6) pueden requerir mantener presionada la tecla `Fn` dependiendo de tu configuración de Mac

### Autocompletado con Tabulador

CQLAI proporciona autocompletado inteligente y consciente del contexto para acelerar tu flujo de trabajo. Presiona `Tab` en cualquier momento para ver las opciones de autocompletado disponibles.

#### Qué se Puede Autocompletar

**Palabras Clave y Comandos CQL:**
- Todas las palabras clave CQL: `SELECT`, `INSERT`, `CREATE`, `ALTER`, `DROP`, etc.
- Meta-comandos: `DESCRIBE`, `CONSISTENCY`, `COPY`, `SHOW`, etc.
- Tipos de datos: `TEXT`, `INT`, `UUID`, `TIMESTAMP`, etc.
- Niveles de consistencia: `ONE`, `QUORUM`, `ALL`, `LOCAL_QUORUM`, etc.

**Objetos de Esquema:**
- Nombres de keyspaces
- Nombres de tablas (dentro del keyspace actual)
- Nombres de columnas (cuando el contexto lo permite)
- Nombres de tipos definidos por el usuario
- Nombres de funciones y agregados
- Nombres de índices

**Formas de las Sentencias:**

CREATE TABLE, INDEX, MATERIALIZED VIEW, TYPE, FUNCTION, AGGREGATE, TRIGGER,
KEYSPACE, ROLE y USER se completan palabra a palabra, a traves de sus palabras
clave, sus parentesis y sus opciones: `CREATE FUNCTION` ofrece desde la lista de
argumentos hasta `CALLED ON NULL INPUT` y el lenguaje.

Tambien SELECT, INSERT, UPDATE, DELETE y BATCH: tras una columna en un WHERE
aparecen los operadores (`=`, `IN`, `CONTAINS KEY`, `BETWEEN`, `LIKE`,
`IS NOT NULL`), tras la tabla las clausulas que pueden seguirla en su orden, y
nada cuando la sentencia ya esta completa.

**Autocompletados Conscientes del Contexto:**
```sql
-- Después de SELECT, sugiere nombres de columnas y palabras clave
SELECT <Tab>           -- Muestra: *, nombres de columnas, DISTINCT, JSON, etc.

-- Después de FROM, sugiere nombres de tablas
SELECT * FROM <Tab>    -- Muestra: tablas disponibles en el keyspace actual

-- Después de USE, sugiere nombres de keyspaces
USE <Tab>              -- Muestra: keyspaces disponibles

-- Después de DESCRIBE, sugiere tipos de objetos
DESCRIBE <Tab>         -- Muestra: KEYSPACE, TABLE, TYPE, etc.

-- Después del comando de consistencia
CONSISTENCY <Tab>      -- Muestra: ONE, QUORUM, ALL, etc.

-- Despues de WITH, sugiere las opciones de tabla y luego sus valores
... WITH <Tab>                        -- Muestra: compaction = , gc_grace_seconds = , etc.
... WITH compaction = {<Tab>          -- Muestra: las claves que toma el mapa
... WITH compaction = {'class': <Tab> -- Muestra: las estrategias de compactacion
... WITH gc_grace_seconds = <Tab>     -- Muestra: <seconds>
... WITH CLUSTERING ORDER BY (b <Tab> -- Muestra: ASC, DESC

-- Un indice se completa hasta su objetivo, su implementacion y sus opciones
CREATE INDEX i ON t (<Tab>           -- Muestra: keys(, values(, entries(, full(, <column name>
... (email) USING <Tab>              -- Muestra: 'sai', 'StorageAttachedIndex', etc.
... USING 'sai' WITH OPTIONS = {<Tab> -- Muestra: las opciones de ese indice
```

**Autocompletado de Rutas de Archivo:**
```sql
-- Para comandos que aceptan rutas de archivo
SOURCE '<Tab>          -- Muestra: archivos en el directorio actual
SOURCE '/ruta/<Tab>    -- Muestra: archivos en /ruta/
```

#### Comportamiento del Autocompletado

- **Insensible a Mayúsculas:** Escribe `sel<Tab>` para obtener `SELECT`
- **Coincidencia Parcial:** Escribe parte de una palabra y presiona Tab
- **Múltiples Coincidencias:** Cuando hay múltiples opciones de autocompletado disponibles:
  - Primer Tab: Muestra autocompletado en línea si es único
  - Segundo Tab: Muestra todas las opciones disponibles en un modal
- **Filtrado Inteligente:** Los autocompletados se filtran según el contexto actual
- **Escape para Cancelar:** Presiona `Esc` para cerrar el modal de autocompletado
- **Qué Escribir:** Donde la siguiente palabra la inventas tú - el nombre de un keyspace, una tabla, una columna, o un valor - la lista lo dice en vez de quedarse vacía: `<table name>`, `<column name>`, `<value>`. Esa nota se muestra en cursiva y nunca se inserta en el prompt.
- **Nombres entre Comillas:** Un keyspace, una tabla o una columna cuyo nombre tiene mayúsculas, empieza por un dígito o un guion bajo, es una palabra reservada como `order`, o tiene otros caracteres que CQL pasaría a minúsculas o rechazaría se inserta entre comillas dobles: `SELECT * FROM My<Tab>` da `"MyKeyspace".`, y la tabla siguiente `"MyKeyspace"."TableA"`. Sin comillas, CQL leería el nombre como `mykeyspace`. También funciona si escribes tú la comilla de apertura.

#### Ejemplos

```sql
-- Autocompletar nombre de tabla
SELECT * FROM us<Tab>
-- Completa a: SELECT * FROM users

-- Autocompletar nivel de consistencia
CONSISTENCY LOC<Tab>
-- Muestra: LOCAL_ONE, LOCAL_QUORUM, LOCAL_SERIAL

-- Autocompletar nombres de columnas después de SELECT
SELECT id, na<Tab> FROM users
-- Completa a: SELECT id, name FROM users

-- Autocompletar rutas de archivo para comando SOURCE
SOURCE 'sche<Tab>
-- Completa a: SOURCE 'schema.cql'

-- Autocompletar opciones del comando COPY
COPY users TO 'file.csv' WITH <Tab>
-- Muestra: HEADER, DELIMITER, NULLVAL, PAGESIZE, etc.

-- Mostrar todas las tablas cuando existen múltiples
SELECT * FROM <Tab>
-- Muestra modal con: users, orders, products, etc.
```

#### Consejos para Uso Efectivo

1. **Usa Tab liberalmente:** El sistema de autocompletado es inteligente y consciente del contexto
2. **Escribe caracteres mínimos:** A menudo 2-3 caracteres son suficientes para obtener un autocompletado único
3. **Usa para descubrir:** Presiona Tab en entrada vacía para ver qué está disponible
4. **Rutas de archivo:** Recuerda incluir comillas para autocompletado de rutas de archivo
5. **Navega autocompletados:** Usa las teclas de flecha para seleccionar entre múltiples opciones, o haz clic en una para usarla. La rueda del ratón recorre la lista

## Comandos Disponibles

CQLAI soporta todos los comandos CQL estándar además de meta-comandos adicionales para funcionalidad mejorada.

### Comandos CQL
Ejecuta cualquier declaración CQL válida soportada por tu clúster de Cassandra:
- DDL: `CREATE`, `ALTER`, `DROP` (KEYSPACE, TABLE, INDEX, etc.)
- DML: `SELECT`, `INSERT`, `UPDATE`, `DELETE`
- DCL: `GRANT`, `REVOKE`
- Otros: `USE`, `TRUNCATE`, `BEGIN BATCH`, etc.

### Meta-Comandos

Los meta-comandos proporcionan funcionalidad adicional más allá del CQL estándar:

#### Gestión de Sesión
- **CONSISTENCY** `<nivel>` - Establecer nivel de consistencia (ONE, QUORUM, ALL, etc.)
  ```sql
  CONSISTENCY QUORUM
  CONSISTENCY LOCAL_ONE
  ```

- **PAGING** `<tamaño>` | OFF - Establecer tamaño de paginación de resultados
  ```sql
  PAGING 1000
  PAGING OFF
  ```

- **TRACING** ON | OFF - Habilitar/deshabilitar trazado de consultas
  ```sql
  TRACING ON
  SELECT * FROM users;
  TRACING OFF
  ```

- **OUTPUT** [FORMATO] - Establecer formato de salida
  ```sql
  OUTPUT          -- Mostrar formato actual
  OUTPUT TABLE    -- Formato de tabla (predeterminado)
  OUTPUT JSON     -- Formato JSON
  OUTPUT EXPAND   -- Formato vertical expandido
  OUTPUT ASCII    -- Formato de tabla ASCII
  ```

#### Descripción de Esquema
- **DESCRIBE** - Mostrar información de esquema
  ```sql
  DESCRIBE KEYSPACES                    -- Listar todos los keyspaces
  DESCRIBE KEYSPACE <nombre>            -- Mostrar definición de keyspace
  DESCRIBE TABLES                       -- Listar tablas en el keyspace actual
  DESCRIBE TABLE <nombre>               -- Mostrar estructura de tabla
  DESCRIBE TYPES                        -- Listar tipos definidos por el usuario
  DESCRIBE TYPE <nombre>                -- Mostrar definición de UDT
  DESCRIBE FUNCTIONS                    -- Listar funciones de usuario
  DESCRIBE FUNCTION <nombre>            -- Mostrar definición de función
  DESCRIBE AGGREGATES                   -- Listar agregados de usuario
  DESCRIBE AGGREGATE <nombre>           -- Mostrar definición de agregado
  DESCRIBE MATERIALIZED VIEWS           -- Listar vistas materializadas
  DESCRIBE MATERIALIZED VIEW <nombre>   -- Mostrar definición de vista
  DESCRIBE INDEX <nombre>               -- Mostrar definición de índice
  DESCRIBE CLUSTER                      -- Mostrar información del clúster
  DESC <keyspace>.<tabla>               -- Atajo para descripción de tabla
  ```

  Un nombre se lee como lo lee CQL: sin comillas, en minúsculas, así que uno con
  mayúsculas va entre comillas dobles - `DESCRIBE TABLE "MyKeyspace"."TableA"`.
  También uno que empieza por un dígito o un guion bajo, o que es una palabra
  reservada.

#### Exportación/Importación de Datos
- **COPY TO** - Exportar datos de tabla a archivo CSV o Parquet
  ```sql
  -- Exportación básica a CSV
  COPY users TO 'users.csv'

  -- Exportar a formato Parquet (autodetectado por extensión)
  COPY users TO 'users.parquet'

  -- Exportar a Parquet con formato y compresión explícitos
  COPY users TO 'data.parquet' WITH FORMAT='PARQUET' AND COMPRESSION='SNAPPY'

  -- Exportar columnas específicas
  COPY users (id, name, email) TO 'users_partial.csv'

  -- Exportar con opciones
  COPY users TO 'users.csv' WITH HEADER = TRUE AND DELIMITER = '|'

  -- Exportar a stdout
  COPY users TO STDOUT WITH HEADER = TRUE

  -- Opciones disponibles:
  -- FORMAT = 'CSV'/'PARQUET' -- Formato de salida (predeterminado: CSV, autodetectado)
  -- HEADER = TRUE/FALSE      -- Incluir encabezados de columna (solo CSV)
  -- DELIMITER = ','          -- Delimitador de campos (solo CSV)
  -- NULLVAL = 'NULL'        -- Cadena a usar para valores NULL
  -- PAGESIZE = 1000         -- Filas por página para exportaciones grandes
  -- COMPRESSION = 'SNAPPY'  -- Para Parquet: SNAPPY, GZIP, ZSTD, LZ4, NONE
  -- CHUNKSIZE = 10000       -- Filas por fragmento para Parquet
  ```

  En un archivo CSV cada valor se escribe como lo escribe Cassandra: un
  timestamp con sus milisegundos y su zona (`2024-01-02 03:04:05.678+0000`),
  una fecha como `2024-02-29`, una duración como `1h30m`, un blob como
  `0x...`. Una lista, un set, un map, una tupla o un tipo definido por el
  usuario se escriben como JSON (`["a", "b"]`, `{"x": 1}`). NULL se escribe
  como `NULLVAL` (`null` salvo que se configure), así que una cadena vacía
  sigue vacía y no se lee de vuelta como NULL. La fila de encabezado tiene solo
  los nombres de las columnas. Una lectura que falla a mitad, o un archivo que
  no se puede escribir, se informa como error, no como una exportación
  terminada.

- **COPY FROM** - Importar datos CSV o Parquet a tabla
  ```sql
  -- Importación básica desde archivo CSV
  COPY users FROM 'users.csv'

  -- Importar desde archivo Parquet (autodetectado)
  COPY users FROM 'users.parquet'

  -- Importar desde Parquet con formato explícito
  COPY users FROM 'data.parquet' WITH FORMAT='PARQUET'

  -- Importar con fila de encabezado (CSV)
  COPY users FROM 'users.csv' WITH HEADER = TRUE

  -- Importar columnas específicas
  COPY users (id, name, email) FROM 'users_partial.csv'

  -- Importar desde stdin
  COPY users FROM STDIN

  -- Importar con opciones personalizadas
  COPY users FROM 'users.csv' WITH HEADER = TRUE AND DELIMITER = '|' AND NULLVAL = 'N/A'

  -- Opciones disponibles:
  -- HEADER = TRUE/FALSE      -- Primera fila contiene nombres de columnas
  -- DELIMITER = ','          -- Delimitador de campos
  -- NULLVAL = 'NULL'        -- Cadena representando valores NULL
  -- MAXROWS = -1            -- Máximo de filas a importar (-1 = ilimitado)
  -- SKIPROWS = 0            -- Número de filas iniciales a saltar
  -- MAXPARSEERRORS = -1     -- Máximo de errores de análisis permitidos (-1 = ilimitado)
  -- MAXINSERTERRORS = 1000  -- Máximo de errores de inserción permitidos
  -- MAXBATCHSIZE = 20       -- Máximo de filas por inserción batch
  -- MAXREQUESTS = 6         -- Trabajadores de lotes concurrentes (paralelismo)
  -- MINBATCHSIZE = 2        -- Mínimo de filas por inserción batch
  -- CHUNKSIZE = 5000        -- Filas entre actualizaciones de progreso
  -- ENCODING = 'UTF8'       -- Codificación del archivo
  -- QUOTE = '"'             -- Carácter de comillas para cadenas
  ```

  Cassandra lee cada campo CSV como el tipo de su columna, así que `02134` en
  una columna de texto sigue siendo texto, y los timestamps, blobs, UUIDs,
  duraciones, colecciones, tuplas y tipos definidos por el usuario se leen tal
  como los escribe `COPY TO`. Las columnas que no están en el archivo se dejan
  como están, no se ponen a NULL.

- **AUTOSAVE** - Guardar la salida de cada consulta en un directorio, según se ejecuta
  ```sql
  AUTOSAVE '/exports/'           -- Cada consulta como archivo de texto
  AUTOSAVE JSON '/exports/'      -- Un archivo JSON por consulta
  AUTOSAVE CSV '/exports/'       -- Un archivo CSV por consulta
  SELECT * FROM users;
  AUTOSAVE OFF                   -- Detener
  ```

- **SAVE** - Guardar resultados de consulta mostrados a archivo (sin re-ejecutar)
  ```sql
  -- Primero ejecuta una consulta
  SELECT * FROM users WHERE status = 'active';

  -- Luego guarda los resultados mostrados en varios formatos:
  SAVE                           -- Diálogo interactivo (elegir formato y nombre de archivo)
  SAVE 'users.csv'               -- Guardar a CSV (formato autodetectado)
  SAVE 'users.json'              -- Guardar a JSON (formato autodetectado)
  SAVE 'users.txt' ASCII         -- Guardar como tabla ASCII
  SAVE 'data.csv' CSV            -- Especificar formato explícitamente

  -- Diferencias clave con AUTOSAVE:
  -- - SAVE exporta los resultados mostrados actualmente
  -- - No necesita re-ejecutar la consulta
  -- - Preserva los datos exactos mostrados en el terminal
  -- - Funciona con resultados paginados (guarda solo páginas cargadas)
  ```

#### Visualización de Información
- **SHOW** - Mostrar información de sesión
  ```sql
  SHOW VERSION          -- Mostrar versión de Cassandra
  SHOW HOST            -- Mostrar detalles de conexión actual
SHOW USER            -- Mostrar el usuario con el que se ha iniciado sesión
  SHOW SESSION         -- Mostrar toda la configuración de sesión
  ```

- **EXPAND** ON | OFF - Activar/desactivar modo de salida expandida
  ```sql
  EXPAND ON            -- Salida vertical (un campo por línea)
  SELECT * FROM users WHERE id = 1;
  EXPAND OFF           -- Salida de tabla normal
  ```

#### Ejecución de Scripts
- **SOURCE** - Ejecutar scripts CQL desde archivo. Un `USE` en el archivo vale para las órdenes que lo siguen, y después del archivo
  ```sql
  SOURCE 'schema.cql'           -- Ejecutar script
  SOURCE '/ruta/a/script.cql'   -- Ruta absoluta
  ```
  El archivo se divide en sentencias igual que la shell divide lo que
  escribes: un punto y coma dentro de una cadena o de un comentario no termina
  una sentencia, y un `BEGIN BATCH` se ejecuta entero. Se rechaza un archivo
  que se carga a sí mismo, directamente o a través de otro.

#### Ayuda
- **HELP** - Abrir la ventana de ayuda, igual que `F1`. `HELP INSERT`, `HELP CREATE TABLE` o cualquier otra orden muestra cómo se escribe, con un ejemplo y un enlace a su página en la [referencia CQL de AxonOps](https://axonops.com/docs/data-platforms/cassandra/cql/). Arrastre sobre el texto para copiarlo. Ctrl+clic en el enlace lo abre en el navegador. Si no se puede abrir un navegador, por ejemplo por ssh, el enlace se copia
  ```sql
  HELP                 -- Mostrar todos los comandos
  HELP DESCRIBE        -- Ayuda para comando específico
  HELP CONSISTENCY     -- Ayuda para niveles de consistencia
  ```

### Comandos de IA
- **.ai** `<consulta en lenguaje natural>` - Generar CQL desde lenguaje natural
  ```sql
  .ai mostrar todos los usuarios con estado activo
  .ai crear una tabla para almacenar sesiones de usuario
  .ai encontrar pedidos realizados en los últimos 30 días
  ```

## Configuración

CQLAI soporta múltiples métodos de configuración para máxima flexibilidad y compatibilidad con configuraciones existentes de Cassandra.

### Precedencia de Configuración

Las fuentes de configuración se cargan en el siguiente orden (las fuentes posteriores sobrescriben las anteriores):

1. **Archivos CQLSHRC** (para compatibilidad con configuraciones cqlsh existentes)
   - `~/.cassandra/cqlshrc` (ubicación estándar)
   - `~/.cqlshrc` (ubicación alternativa)
   - `$CQLSH_RC` (si se establece la variable de entorno)

2. **Archivos de configuración JSON de CQLAI**
   - `./cqlai.json` (directorio actual)
   - `~/.cassandra/cqlai.json` (junto a `cqlshrc`, y donde se crea uno nuevo)
   - `~/.cqlai.json` (directorio home del usuario, donde iba antes)
   - `~/.config/cqlai/config.json` (directorio de configuración XDG)

3. **Variables de entorno**
   - `CQLAI_HOST`, `CQLAI_PORT`, `CQLAI_KEYSPACE`, etc.
   - `CASSANDRA_HOST`, `CASSANDRA_PORT` (para compatibilidad)

4. **Banderas de línea de comandos** (prioridad más alta)
   - `--host`, `--port`, `--keyspace`, `--username`, `--password`, etc.

### Compatibilidad con CQLSHRC

CQLAI puede leer archivos CQLSHRC estándar usados por la herramienta tradicional `cqlsh`, haciendo la migración transparente.

**Secciones CQLSHRC soportadas:**
- `[connection]` - hostname, port, configuración ssl
- `[authentication]` - keyspace, ruta de archivo de credenciales
- `[auth_provider]` - módulo de autenticación y nombre de usuario
- `[ssl]` - configuración de certificados SSL/TLS

**Ejemplo de archivo CQLSHRC:**
```ini
; ~/.cassandra/cqlshrc
[connection]
hostname = cassandra.example.com
port = 9042
ssl = true

[authentication]
keyspace = mi_keyspace
credentials = ~/.cassandra/credentials

[ssl]
certfile = ~/certs/ca.pem
userkey = ~/certs/client-key.pem
usercert = ~/certs/client-cert.pem
validate = true
```

Consulta [CQLSHRC_SUPPORT.md](docs/CQLSHRC_SUPPORT.md) para detalles completos de compatibilidad con CQLSHRC.

### Configuración JSON de CQLAI

Para características avanzadas y configuración de IA, CQLAI usa su propio formato JSON:

**Ejemplo `cqlai.json`:**
```json
{
  "host": "127.0.0.1",
  "port": 9042,
  "keyspace": "",
  "username": "cassandra",
  "password": "cassandra",
  "requireConfirmation": true,
  "consistency": "LOCAL_ONE",
  "pageSize": 100,
  "maxMemoryMB": 10,
  "connectTimeout": 10,
  "requestTimeout": 10,
  "debug": false,
  "historyFile": "~/.cassandra/cqlai_history",
  "aiHistoryFile": "~/.cassandra/cqlai_ai_history",
  "ssl": {
    "enabled": false,
    "certPath": "/ruta/a/client-cert.pem",
    "keyPath": "/ruta/a/client-key.pem",
    "caPath": "/ruta/a/ca-cert.pem",
    "hostVerification": true,
    "insecureSkipVerify": false
  },
  "ai": {
    "provider": "openai",
    "apiKey": "sk-...",
    "model": "gpt-6.2-sol"
  }
}
```

**Nota:** También puedes usar el campo `url` para sobrescribir el endpoint de la API para APIs compatibles con OpenAI:
```json
{
  "ai": {
    "provider": "openai",
    "apiKey": "tu-clave-api",
    "url": "https://api.synthetic.new/openai/v1",
    "model": "hf:Qwen/Qwen3-235B-A22B-Instruct-2507"
  }
}
```

### Configuración de Proveedor de IA

**Nota:** Las características de IA son completamente opcionales. CQLAI funciona como un shell CQL completo sin ninguna configuración de IA.

Para habilitar la generación de consultas potenciada por IA, configura tu proveedor preferido en la sección `ai` de tu archivo `cqlai.json`.

#### OpenAI (GPT-6)

Usa OpenAI para generación de consultas de alta calidad y propósito general. Requiere una clave API de OpenAI.

- **Obtener Clave API:** [platform.openai.com/api-keys](https://platform.openai.com/api-keys)
- **Modelos Recomendados:**
  - `gpt-6.2-sol` (predeterminado)
  - `gpt-6.3-astra` (más capaz, más caro)
  - `gpt-6-luna` (más rápido, más económico)

**Configuración:**
```json
{
  "ai": {
    "provider": "openai",
    "apiKey": "sk-...",
    "model": "gpt-6.2-sol"
  }
}
```

#### Anthropic (Claude 3)

Usa Anthropic para modelos potentes y conscientes del contexto. Ideal para consultas complejas y razonamiento. Requiere una clave API de Anthropic.

- **Obtener Clave API:** [console.anthropic.com/settings/keys](https://console.anthropic.com/settings/keys)
- **Modelos Recomendados:**
  - `claude-opus-5` (predeterminado, el más capaz)
  - `claude-sonnet-5` (más rápido, menos costoso)
  - `claude-haiku-4-5` (el más rápido)

**Configuración:**
```json
{
  "ai": {
    "provider": "anthropic",
    "apiKey": "sk-ant-...",
    "model": "claude-opus-5"
  }
}
```

#### Google Gemini

Usa Google Gemini para un modelo rápido y capaz de Google. Requiere una clave API de Google AI Studio.

- **Obtener Clave API:** [aistudio.google.com/app/apikey](https://aistudio.google.com/app/apikey)
- **Modelo Recomendado:**
  - `gemini-3.8-flash` (predeterminado)

**Configuración:**
```json
{
  "ai": {
    "provider": "gemini",
    "apiKey": "...",
    "model": "gemini-3.8-flash"
  }
}
```

#### Synthetic (Múltiples Modelos de Código Abierto)

Usa Synthetic para acceder a una amplia selección de modelos de IA de código abierto a precios muy razonables. Synthetic proporciona una API compatible con OpenAI que facilita trabajar con varios modelos de código abierto.

- **Comenzar:** [synthetic.new](https://synthetic.new/)
- **Documentación de API:** [dev.synthetic.new/docs](https://dev.synthetic.new/docs)
- **Modelo Recomendado:**
  - `hf:Qwen/Qwen3-235B-A22B-Instruct-2507` (recomendado, aunque no hemos probado exhaustivamente todos los modelos)
- **Modelos Disponibles:** Ver [Always-On Models](https://dev.synthetic.new/docs/api/models#always-on-models)

**Configuración:**
```json
{
  "ai": {
    "provider": "openai",
    "apiKey": "tu-clave-api-synthetic",
    "url": "https://api.synthetic.new/openai/v1",
    "model": "hf:Qwen/Qwen3-235B-A22B-Instruct-2507"
  }
}
```

**Beneficios Clave:**
- Acceso a una amplia variedad de modelos de código abierto
- Precios rentables
- API compatible con OpenAI para fácil integración
- Sin dependencia de proveedor

**Notas:**
- Synthetic presenta una interfaz compatible con OpenAI, por lo que usas el proveedor `openai` en tu configuración
- El campo `url` sobrescribe el endpoint de OpenAI predeterminado para apuntar a Synthetic
- A OpenAI se le pregunta mediante su API Responses; a una `url` que no sea de OpenAI, mediante chat completions
- Se requiere una clave API - obténla de [synthetic.new](https://synthetic.new/)

#### Ollama (Modelos Locales)

Usa Ollama para ejecutar modelos de IA localmente o conectarte a APIs compatibles con OpenAI. Ollama te permite ejecutar modelos de lenguaje potentes en tu propio hardware sin enviar datos a servicios externos.

- **Comenzar:** [ollama.ai](https://ollama.ai)
- **Modelos Recomendados:**
  - `llama3.2` (Llama 3.2 de Meta)
  - `codellama` (Llama especializado en código)
  - `mistral` (Modelo de Mistral AI)
  - `qwen2.5-coder` (Modelo de código de Alibaba)

**Configuración:**
```json
{
  "ai": {
    "provider": "ollama",
    "model": "llama3.2",
    "url": "http://localhost:11434/v1"
  }
}
```

**Variables de Entorno:**
- `OLLAMA_URL` - URL del servidor Ollama personalizado (predeterminado: `http://localhost:11434/v1`)
- `OLLAMA_MODEL` - Modelo a usar

**Notas:**
- No se requiere clave API para instalaciones locales de Ollama
- Soporta URLs personalizadas para servidores Ollama remotos o endpoints compatibles con OpenAI
- El campo `url` puede establecerse a nivel superior (`ai.url`) o específico del proveedor (`ai.ollama.url`)

#### OpenRouter (Múltiples Modelos)

Usa OpenRouter para acceder a múltiples modelos de IA a través de una sola API.

- **Obtener Clave API:** [openrouter.ai/keys](https://openrouter.ai/keys)
- **Modelos Disponibles:** Ver [openrouter.ai/models](https://openrouter.ai/models)

**Configuración:**
```json
{
  "ai": {
    "provider": "openrouter",
    "apiKey": "sk-or-...",
    "model": "anthropic/claude-opus-5",
    "url": "https://openrouter.ai/api/v1"
  }
}
```

**Variables de Entorno:**
- `OPENROUTER_API_KEY` - Clave API de OpenRouter
- `OPENROUTER_MODEL` - Modelo a usar
- `OPENROUTER_URL` - URL personalizada de OpenRouter (predeterminado: `https://openrouter.ai/api/v1`)

#### Proveedor Mock (para Pruebas)

El proveedor `mock` es el predeterminado y no requiere clave API. Es útil para probar el flujo de trabajo de IA o para usuarios que no necesitan capacidades de IA reales. Genera consultas simples y predecibles basadas en palabras clave.

**Configuración:**
```json
{
  "ai": {
    "provider": "mock"
  }
}
```

#### Usar Variables de Entorno para Claves API y URLs

Para mejor seguridad, puedes proporcionar claves API y URLs personalizadas mediante variables de entorno en lugar de escribirlas en el archivo de configuración.

**Claves API:**
- **OpenAI:** `OPENAI_API_KEY`
- **Anthropic:** `ANTHROPIC_API_KEY`
- **Google Gemini:** `GEMINI_API_KEY`
- **OpenRouter:** `OPENROUTER_API_KEY`

**URLs Personalizadas:**
- **Ollama:** `OLLAMA_URL` (predeterminado: `http://localhost:11434/v1`)
- **OpenRouter:** `OPENROUTER_URL` (predeterminado: `https://openrouter.ai/api/v1`)

Si se establece una variable de entorno, se utilizará incluso si hay un valor presente en `cqlai.json`.

**Opciones de Configuración:**

| Opción | Tipo | Predeterminado | Descripción |
|--------|------|---------|-------------|
| `host` | string | `127.0.0.1` | Dirección del host de Cassandra |
| `port` | number | `9042` | Puerto de Cassandra |
| `keyspace` | string | `""` | Keyspace predeterminado a usar |
| `username` | string | `""` | Nombre de usuario para autenticación |
| `password` | string | `""` | Contraseña para autenticación |
| `requireConfirmation` | boolean | `true` | Requerir confirmación para comandos destructivos (DROP, DELETE, TRUNCATE) |
| `consistency` | string | `LOCAL_ONE` | Nivel de consistencia predeterminado (ANY, ONE, TWO, THREE, QUORUM, ALL, LOCAL_QUORUM, EACH_QUORUM, LOCAL_ONE) |
| `pageSize` | number | `100` | Número de filas por página |
| `maxMemoryMB` | number | `10` | Memoria máxima para resultados de consultas en MB |
| `connectTimeout` | number | `10` | Tiempo de espera de conexión en segundos |
| `requestTimeout` | number | `10` | Tiempo de espera de petición en segundos |
| `historyFile` | string | `~/.cassandra/cqlai_history` | Ruta al archivo de historial de comandos CQL (soporta expansión `~`). Se mueve desde `~/.cqlai/history` la primera vez que se usa |
| `aiHistoryFile` | string | `~/.cassandra/cqlai_ai_history` | Ruta al archivo de historial de comandos IA (soporta expansión `~`). Se mueve desde `~/.cqlai/ai_history` la primera vez que se usa |
| `debug` | boolean | `false` | Habilitar registro de depuración |

### Ubicaciones de Archivos de Configuración

CQLAI busca archivos de configuración en las siguientes ubicaciones:

**Archivos CQLSHRC:**
1. `$CQLSH_RC` (si se establece la variable de entorno)
2. `~/.cassandra/cqlshrc` (ubicación estándar de cqlsh)
3. `~/.cqlshrc` (ubicación alternativa)

**Archivos JSON de CQLAI:**
1. `./cqlai.json` (directorio de trabajo actual)
2. `~/.cassandra/cqlai.json` (junto a `cqlshrc`)
3. `~/.cqlai.json` (directorio home del usuario)
4. `~/.config/cqlai/config.json` (directorio de configuración XDG en Linux/macOS)

### Variables de Entorno

Variables de entorno comunes:
- `CQLAI_HOST` o `CASSANDRA_HOST` - Host de Cassandra
- `CQLAI_PORT` o `CASSANDRA_PORT` - Puerto de Cassandra
- `CQLAI_KEYSPACE` - Keyspace predeterminado
- `CQLAI_USERNAME` - Nombre de usuario para autenticación
- `CQLAI_PASSWORD` - Contraseña para autenticación
- `CQLAI_VAULT_PATH` - Ruta de Vault/OpenBao de la que leer el usuario y la contraseña
- `CQLAI_PAGE_SIZE` - Tamaño de paginación en modo batch (predeterminado: 100)
- `CQLAI_NO_CONFIRM` - Establecer a `true` o `1` para desactivar confirmaciones de comandos destructivos
- `CQLSH_RC` - Ruta a archivo CQLSHRC personalizado

### Migración desde cqlsh

Si estás migrando desde `cqlsh`, CQLAI leerá automáticamente tu archivo existente `~/.cassandra/cqlshrc`. No se necesitan cambios para comenzar a usar CQLAI con tu configuración existente de Cassandra.

## Generación de Consultas Potenciada por IA

CQLAI incluye capacidades de IA integradas para convertir lenguaje natural en consultas CQL. Simplemente prefija tu solicitud con `.ai`:

### Ejemplos

```sql
-- Consultas simples
.ai mostrar todos los usuarios
.ai encontrar productos con precio menor a 100
.ai contar pedidos del mes pasado

-- Operaciones complejas
.ai crear una tabla para almacenar comentarios de clientes con id, customer_id, rating y comment
.ai actualizar estado de usuario a inactivo donde last_login sea mayor a 90 días
.ai eliminar todas las sesiones expiradas

-- Exploración de esquema
.ai qué tablas hay en este keyspace
.ai describir la estructura de la tabla users
```

### Cómo Funciona

1. **Entrada en Lenguaje Natural**: Escribe `.ai` seguido de tu solicitud en español
2. **Contexto de Esquema**: CQLAI extrae automáticamente tu esquema actual para proporcionar contexto
3. **Generación de Consulta**: La IA genera un plan de consulta estructurado
4. **Vista Previa y Confirmación**: Revisa el CQL generado antes de la ejecución
5. **Ejecutar o Editar**: Elige ejecutar, editar o cancelar la consulta

### Proveedores de IA Soportados

Configura tu proveedor de IA preferido en `cqlai.json`:

- **[OpenAI](https://openai.com/)** (GPT-6)
- **[Anthropic](https://www.anthropic.com/)** (Claude 3)
- **[Google Gemini](https://ai.google.dev/)**
- **[Synthetic](https://synthetic.new/)** (Múltiples modelos de código abierto)
- **[Ollama](https://ollama.ai/)** (Modelos locales o APIs compatibles con OpenAI)
- **[OpenRouter](https://openrouter.ai/)** (Acceso a múltiples modelos)
- **Mock** (predeterminado, para pruebas sin claves API)

### Características de Seguridad

- **Solo lectura por defecto**: La IA prefiere consultas SELECT a menos que se solicite explícitamente modificar
- **Advertencias de operaciones peligrosas**: Operaciones DROP, DELETE, TRUNCATE muestran advertencias
- **Confirmación requerida**: Operaciones destructivas requieren confirmación adicional
- **Validación de esquema**: Las consultas se validan contra tu esquema actual

### Desactivar Confirmaciones

Para automatización y scripts, puedes desactivar las confirmaciones para comandos destructivos (DROP, DELETE, TRUNCATE) usando cualquiera de estos métodos:

1. **Bandera de línea de comandos**:
   ```bash
   cqlai --no-confirm -e "TRUNCATE my_table;"
   ```

2. **Variable de entorno**:
   ```bash
   export CQLAI_NO_CONFIRM=true
   cqlai -e "DROP TABLE old_data;"
   ```

3. **Archivo de configuración** (`cqlai.json`):
   ```json
   {
     "requireConfirmation": false
   }
   ```

**Nota**: Usar con precaución en entornos de producción. Estas configuraciones desactivan las confirmaciones de seguridad que ayudan a prevenir pérdida accidental de datos.

## Servidor MCP

`cqlai mcp` permite que un asistente de IA trabaje con un clúster de Cassandra a
través de CQLAI. El asistente se conecta mediante el
[Model Context Protocol](https://modelcontextprotocol.io) (MCP). CQLAI mantiene
la conexión, ejecuta las sentencias y devuelve los resultados en JSON.

El asistente es el cliente MCP. En este modo CQLAI no llama a ningún proveedor
de IA, y no hace falta configurar ninguno.

El servidor nunca cambia datos ni esquema. Cuando hace falta un cambio, el
modelo lo propone: CQLAI dice qué hará, y tú decides si lo ejecutas.

### Arrancarlo

Hay dos formas de ejecutarlo.

**`cqlai mcp`** abre la shell como siempre y sirve MCP desde ella, en
`http://127.0.0.1:7845/mcp` salvo que se configure otra dirección. Sirve la conexión que elijas en `FILE > CONNECT`,
con los ajustes de esa conexión, y la sigue cuando eliges otra. Arranca haya o
no un clúster disponible; si no lo hay, abre `CONNECT` para que elijas uno. La
barra de estado muestra `MCP: :7845` mientras sirve.

`FILE > MCP SERVER` imprime lo que hay que añadir a la configuración del
cliente, listo para copiar:

```json
{
  "mcpServers": {
    "cqlai": {
      "type": "http",
      "url": "http://127.0.0.1:7845/mcp"
    }
  }
}
```

**El token.** Está desactivado salvo que lo actives: marca `Require token` en
MCP SERVER de PREFERENCES, pon `"token": true` en el bloque `mcp` de
`cqlai.json`, o arranca con `cqlai mcp --token`. Entonces cada petición tiene
que llevarlo, y la configuración del cliente de arriba lleva una entrada
`headers` con él:

```json
"headers": { "Authorization": "Bearer <token>" }
```

El token está en `~/.cassandra/cqlai_mcp_token`, que solo tú
puedes leer. El archivo se crea la primera vez que `cqlai mcp` arranca con el token activado, y el
token es el mismo cada vez que arranca la shell, así que la configuración del
cliente no cambia. Hay dos formas de obtenerlo:

- En la shell: `FILE > MCP SERVER` imprime la configuración del cliente con el
  token ya puesto en la cabecera `Authorization`.
- En una terminal: `cat ~/.cassandra/cqlai_mcp_token`

CQLAI 0.3.3 y anteriores guardaban el token en `~/.cqlai_mcp_token`, y el
registro de auditoría en `~/.cqlai_mcp_audit.log`. Los dos se mueven a
`~/.cassandra` la próxima vez que se usan, así que un cliente configurado con
el token antiguo sigue funcionando.

Quien tenga el token puede usar lo que el servidor permite: guárdalo como una
contraseña y no lo incluyas en nada que compartas. Para cambiarlo, borra el
archivo: el siguiente `cqlai mcp` crea uno nuevo, y la configuración del cliente
necesita el token nuevo. Si alguien más que tú puede leer el archivo, CQLAI no
lo usa y lo dice; `chmod 600 ~/.cassandra/cqlai_mcp_token` lo arregla.

**Servirlo en otra dirección, con TLS.** Estos ajustes están en MCP SERVER de
PREFERENCES, en el bloque `mcp` de `cqlai.json`, y como opciones de
`cqlai mcp`. Se aplican al arrancar `cqlai mcp`.

| PREFERENCES | `cqlai.json` | Opción | Qué hace |
|---|---|---|---|
| Listen on | `listen` | `--listen` | La dirección en la que sirve. `127.0.0.1` si no se configura |
| Port | `port` | `--port` | El puerto. `7845` si no se configura |
| Require token | `token` | `--token` | Cada petición tiene que llevar el token. Desactivado si no se configura |
| TLS certificate | `tlsCert` | `--tls-cert` | Sirve HTTPS con este certificado (PEM) |
| TLS key | `tlsKey` | `--tls-key` | La clave privada del certificado (PEM) |
| TLS client CA | `tlsClientCA` | `--tls-client-ca` | Pide a cada cliente un certificado firmado por esta CA (PEM) |

En cualquier dirección que no sea la de esta máquina (`127.0.0.1`, `::1` o
`localhost`), la red puede llegar al servidor. Entonces tiene que usar TLS, y el
token o una CA de cliente. Sin ellos no arranca: la barra de estado muestra
`MCP: OFF`, y `FILE > MCP SERVER` dice por qué. Por ejemplo:

```json
{
  "mcp": {
    "listen": "0.0.0.0",
    "token": true,
    "tlsCert": "/etc/cqlai/server.pem",
    "tlsKey": "/etc/cqlai/server.key"
  }
}
```

**`cqlai mcp --headless`** no tiene shell. Es para un cliente que arranca CQLAI
y habla con él por stdin y stdout:

```json
{
  "mcpServers": {
    "cassandra-prod": {
      "command": "cqlai",
      "args": ["mcp", "--headless", "--connection", "prod"]
    }
  }
}
```

`--connection` elige una conexión guardada por su nombre; sin ella se usa la
conexión por defecto. La contraseña es la guardada con la conexión, o
`CQLAI_PASSWORD`. Arranca haya o no clúster, y se conecta en la primera llamada.

| Opción | Qué hace |
|---|---|
| `--headless` | Sin shell: MCP por stdin y stdout |
| `--port N` | El puerto en el que la shell sirve MCP (por defecto: el ajuste, o 7845) |
| `--listen DIRECCIÓN` | La dirección en la que la shell sirve MCP (por defecto: el ajuste, o 127.0.0.1) |
| `--token` | Cada petición tiene que llevar el token (por defecto: el ajuste, o desactivado) |
| `--tls-cert ARCHIVO`, `--tls-key ARCHIVO` | Sirve HTTPS con este certificado y esta clave (PEM) |
| `--tls-client-ca ARCHIVO` | Pide a cada cliente un certificado firmado por esta CA (PEM) |
| `--connection NOMBRE` | Headless: la conexión guardada que se usa |
| `--vault-path RUTA` | Headless: lee el usuario y la contraseña de esta ruta de Vault/OpenBao |
| `--permit SELECT,DESCRIBE` | Solo estas órdenes, de las que permiten los ajustes |
| `--keyspaces ks1,ks2` | Solo estos keyspaces son visibles, de los que permiten los ajustes |
| `--max-rows N` | El tamaño de página, si es menor que el de los ajustes |
| `--audit-log RUTA` | Dónde va el registro de auditoría; `-` lo desactiva |
| `--config-file RUTA` | El archivo de configuración que se lee |

Las opciones que dicen qué puede hacer el servidor solo pueden restringir lo
que permiten los ajustes. Nunca lo amplían. `--port`, `--listen`, `--token` y
las opciones TLS dicen cómo se sirve, y sustituyen a los ajustes.

### Las herramientas

| Herramienta | Qué hace |
|---|---|
| `connection_info` | A qué está conectado el servidor y qué puede hacer allí. El modelo debería llamarla primero. |
| `list_keyspaces` | Los keyspaces visibles, incluidos los virtuales |
| `list_tables` | Las tablas de un keyspace, cada una con su clave de partición y de clustering |
| `get_schema` | Las claves y columnas de una tabla |
| `fuzzy_search` | Keyspaces y tablas cuyo nombre coincide con una palabra: escrito igual, o que suena igual, sin vocales o letras, o con una letra mal (`hyto` encuentra `hayato`). Dice por qué coincide cada uno. |
| `describe` | La definición CQL de un keyspace, tabla, tipo, índice, vista, función o agregado, tal como la imprime `DESCRIBE` |
| `query` | Ejecuta un `SELECT` y devuelve una página de filas, con un token para la siguiente; todas las filas con `Auto fetch` |
| `trace_query` | Ejecuta un `SELECT` con trazado y devuelve la traza con las filas |
| `node_status` | La configuración del nodo, sus pools de hilos, clientes conectados, cachés, compactaciones o uso de disco, desde sus tablas virtuales (Cassandra 4.0 y posteriores). Los ajustes con secretos se ocultan. |
| `table_size` | La estimación de Cassandra del número de particiones de una tabla y su tamaño medio |
| `list_roles` | Los roles, y los permisos de uno; nunca sus contraseñas |
| `propose_change` | Propone un cambio para que lo ejecutes tú. CQLAI nunca lo ejecuta. Ver abajo. |

Las cuatro primeras son las mismas herramientas que usa la IA de la vista `CHAT`.
Una herramienta solo se ofrece si los ajustes permiten lo que necesita: sin
`SELECT`, no se ofrecen `query`, `trace_query`, `node_status` ni `table_size`.

El servidor también ofrece:

- **Recursos:** la definición de cada keyspace visible, y la de cualquier tabla
  en `cql://schema/{keyspace}/{table}`, para que el cliente la lea y la adjunte.
  Se avisa al cliente cuando cambia el esquema, se cambie donde se cambie.
- **Prompts:** `review_table`, que revisa la definición de una tabla, y
  `diagnose_query`, que traza una consulta y explica en qué se va su tiempo.
  Usan las mismas instrucciones que `Alt+A` en la shell.

### Cambios propuestos

El servidor MCP nunca ejecuta `INSERT`, `UPDATE`, `DELETE`, `BATCH`, `CREATE`,
`ALTER`, `DROP` ni `TRUNCATE`. Un modelo que quiere uno llama a
`propose_change` con la sentencia. CQLAI la comprueba - una sentencia, tablas
con su keyspace, ninguna oculta - y devuelve, sin ejecutarla:

- la sentencia, lista para copiar;
- la conexión en la que se ejecutaría;
- lo que hará: avisos escritos en CQLAI para cada tipo de sentencia, no la
  explicación del propio modelo. Por ejemplo, que `DROP TABLE` borra los datos
  en todos los nodos y solo se hace snapshot si `auto_snapshot` está activo; que
  borrar una columna no se puede deshacer; que cambiar la replicación no mueve
  datos hasta que reparas; que un `DELETE` sin la clave primaria completa borra
  una partición entera; que `INSERT` sobrescribe una fila existente.

Se indica al modelo que te muestre la sentencia y todos los avisos.

En `cqlai mcp`, la propuesta aparece también en la shell: los avisos en la
Consola y la sentencia en el prompt, sin ejecutar. Pulsa Enter para
ejecutarla. La shell siempre pregunta antes, con Cancelar seleccionado, diga
lo que diga el ajuste `Confirm changes`, porque nadie la escribió. Si la
editas, es tuya, y se confirma como cualquier sentencia que escribas.

### Las sentencias rechazadas se devuelven

Cuando tus ajustes rechazan algo - `SELECT` no permitido, un keyspace o tabla
ocultos, una columna ocultada, un escaneo - la respuesta no es solo
"rechazado". Da el motivo y la sentencia exacta, e indica al modelo que te la
muestre, para que la ejecutes tú si quieres. Una herramienta que tus ajustes
no ofrecen hace lo mismo con la sentencia que habría ejecutado: `describe`
devuelve su `DESCRIBE`, `list_roles` su `LIST ROLES`.

En `cqlai mcp`, la sentencia se pone también en el prompt, sin ejecutar, con
el motivo en la Consola, y se confirma antes de ejecutarse, como un cambio
propuesto.

Con un rechazo no vuelve nada del clúster: solo la sentencia, que es la del
propio modelo. `GRANT`, `REVOKE`, los cambios de roles y usuarios, `USE`, y lo
que no sea una sentencia que CQLAI pueda leer, se rechazan sin devolverse.

### Qué puede hacer el modelo

Se configura en la ventana `PREFERENCES`, en dos secciones:

- **MCP SERVER**: los keyspaces que ve el modelo, las tablas que nunca ve, las
  columnas cuyos valores se ocultan, si se permiten los escaneos, los límites y
  dónde va el registro de auditoría.
- **MCP SERVER - PERMITTED COMMANDS**: `SELECT`, `DESCRIBE` y `LIST`, cada una
  permitida o no. Las tres están permitidas salvo que digas lo contrario. Nada
  que cambie datos o esquema se puede permitir: solo se propone.

`CONNECT` tiene las mismas dos secciones para cada conexión guardada. Lo de una
conexión solo puede restringir lo de `PREFERENCES`; una orden que
`PREFERENCES` no permite aparece atenuada y no se puede marcar.

Los ajustes se guardan en `cqlai.json`, bajo `mcp`. En la shell se aplican en
cuanto se guarda `PREFERENCES` o `CONNECT`: una orden que desmarcas se rechaza
desde la siguiente llamada, sin reconectar. El puerto se aplica cuando
`cqlai mcp` vuelve a arrancar, y un servidor headless lee sus ajustes al
arrancar.

### Seguridad

No se confía en el modelo: puede equivocarse, y el texto que lee del clúster
puede intentar dirigirlo. Por eso cada regla se aplica en CQLAI, en cada
llamada, pida lo que pida el modelo.

- **Una sentencia por llamada.** `SELECT ...; DROP ...` se rechaza.
- **Solo se ejecutan las lecturas permitidas.** CQLAI clasifica la sentencia;
  lo que no reconoce se rechaza.
- **Los cambios nunca se ejecutan.** Se proponen, con lo que harán, para que los
  ejecutes tú. `GRANT`, `REVOKE`, los cambios de roles y usuarios y `USE` ni
  siquiera se proponen.
- **Las tablas se nombran como `keyspace.tabla`.** Un nombre sin keyspace se
  rechaza.
- **Lo oculto sigue oculto.** Los keyspaces y tablas ocultos no se listan, no
  se describen, no se encuentran al buscar y no se nombran en un error.
  `system_auth`, que guarda los hashes de las contraseñas, siempre está oculto.
- **Los keyspaces del sistema.** Sin lista de keyspaces, `system`,
  `system_schema`, `system_traces` y los demás keyspaces `system_` solo son
  visibles si se marca `System keyspaces` en MCP SERVER de PREFERENCES
  (`"systemKeyspaces": true`). Con una lista, incluya los que quiera.
  `node_status` lee `system_views` en ambos casos, salvo que esté en deny o
  falte en una lista de keyspaces.
- **Las tablas del sistema omiten lo que se oculta.** `system_schema`,
  `system.size_estimates` y algunas tablas virtuales tienen una fila por cada
  keyspace y tabla. Si se oculta algo - con deny, una lista de keyspaces, o sin
  los keyspaces del sistema - se omite cada fila sobre algo oculto, y un
  `SELECT` sobre esas tablas tiene que devolver `keyspace_name` (y el nombre de
  la tabla) con su propio nombre, para comprobar cada fila. Si no se oculta
  nada, se leen tal cual. Las filas que describen las tablas de `system_auth`
  se mantienen: son iguales en todos los clústeres. Sus datos siguen ocultos.
- **Columnas ocultadas.** Sus valores vuelven como `[redacted]`. En una tabla
  con columnas ocultadas, un `SELECT` tiene que usar `*` o nombres de columna,
  sin `JSON`, alias ni funciones, y sin condiciones sobre esas columnas.
- **Las vistas materializadas siguen a su tabla.** Una vista contiene las
  filas de su tabla base, así que una entrada deny o una ocultación de la tabla
  vale para cada vista de ella.
- **Ajustes secretos.** En `system_views.settings`, el valor de cualquier
  ajuste cuyo nombre contiene `password`, `secret` o `credential` vuelve como
  `[redacted]`, tanto desde `query` como desde `node_status`. Un `SELECT` ahí
  tiene que usar `*` o nombres de columna, y solo puede filtrar por `name`.
- **Permisos sobre lo oculto.** `list_roles` omite un permiso sobre un
  keyspace o una tabla oculta, que lo nombraría.
- **Escaneos.** `ALLOW FILTERING` y los agregados entre particiones se
  rechazan salvo que se permitan.
- **Páginas.** Una consulta devuelve 100 filas cada vez salvo que `Page size`
  diga otra cosa, o el cliente pida otro número con `page_size`, que se usa
  tal cual. Con `Auto fetch` marcado (`"autoFetch": true`), una consulta
  devuelve todas las filas en una llamada, leyendo ella misma las páginas. En
  una tabla grande pueden ser muchas.
- **Límites.** Una llamada a la vez, hasta 60 por minuto. Leer un recurso o
  un prompt cuenta como una llamada, y un cambio del límite en PREFERENCES vale
  desde la siguiente llamada. Cada página leída tiene el tiempo de espera de la
  petición. Los valores largos se recortan.
- **Sin credenciales.** Ninguna herramienta recibe ni devuelve un usuario o una
  contraseña.
- **Esta máquina salvo que se configure otra, y nunca una página web.** La
  shell sirve MCP en `127.0.0.1` salvo que `Listen on` diga otra cosa. Se
  rechaza una petición de una página web en un navegador. El token está
  desactivado salvo que se active, y sin él cualquier cosa en esta máquina
  puede usar lo que el servidor permite. En cualquier otra dirección, se
  exigen TLS y el token o un certificado de cliente.
- **Una sesión propia.** El servidor usa una sesión propia con el clúster, así
  que las consultas del modelo nunca cambian la consistencia ni el trazado de tu
  shell.
- **Registro de auditoría.** Cada llamada se escribe en
  `~/.cassandra/cqlai_mcp_audit.log`, rechazos incluidos. Las sentencias se
  registran con sus valores cambiados por `?` - cadenas, números, UUIDs y
  booleanos - y a un error que repite un valor se le quita. Nunca se registra
  una fila. Solo tú puedes leerlo.

El control más fuerte es el rol de Cassandra con el que entra CQLAI. Dale a la
conexión del servidor MCP un rol propio que solo pueda leer lo necesario:

```sql
CREATE ROLE mcp_reader WITH LOGIN = true AND PASSWORD = '...';
GRANT SELECT ON KEYSPACE shop TO mcp_reader;
GRANT SELECT ON KEYSPACE system_traces TO mcp_reader;  -- para trace_query
GRANT DESCRIBE ON ALL ROLES TO mcp_reader;              -- para LIST ROLES
```

Lo que CQLAI no puede controlar: todo lo que devuelve una herramienta llega al
proveedor del modelo. Usa los keyspaces visibles y las columnas ocultadas para
dejar fuera lo que no debe salir.

## Soporte de Apache Parquet

CQLAI proporciona soporte integral para el formato Apache Parquet, haciéndolo ideal para flujos de trabajo de análisis de datos e integración con ecosistemas de datos modernos.

### Beneficios Clave

- **Almacenamiento Eficiente**: Formato columnar con excelente compresión (50-80% más pequeño que CSV)
- **Análisis Rápido**: Optimizado para consultas analíticas en Spark, Presto y otros motores
- **Preservación de Tipos**: Mantiene tipos de datos de Cassandra incluyendo colecciones y UDTs. Un `decimal`, `varint` o `duration` se escribe como texto - `-12.345`, `1mo2d1h30m` - para conservar cada dígito, mes y día, y `COPY FROM` lo lee de vuelta como su tipo
- **Listo para Aprendizaje Automático**: Compatibilidad directa con pandas, PyArrow y frameworks de ML
- **Soporte de Streaming**: Streaming eficiente en memoria para conjuntos de datos grandes: las filas se escriben en el archivo según se leen, no se guardan hasta el final
- **Exportaciones Particionadas**: Cualquier número de valores de partición. Si se cierra el archivo de una partición para dejar sitio a otra, se continúa en un nuevo `part-NNNNN.parquet`, nunca se sobrescribe

### Ejemplos Rápidos

```sql
-- Exportar a Parquet (autodetectado por extensión)
COPY users TO 'users.parquet';

-- Exportar con compresión
COPY events TO 'events.parquet' WITH FORMAT='PARQUET' AND COMPRESSION='ZSTD';

-- Importar desde Parquet
COPY users FROM 'users.parquet';

-- Capturar resultados de consulta en formato Parquet
AUTOSAVE PARQUET 'results/';
SELECT * FROM large_table WHERE condition = true;
AUTOSAVE OFF;
```

### Características Soportadas

- Todos los tipos primitivos de Cassandra (int, text, timestamp, uuid, etc.)
- Tipos de colección (list, set, map)
- Tipos Definidos por el Usuario (UDTs)
- Colecciones congeladas
- Tipos vectoriales para cargas de trabajo de ML (Cassandra 5.0+)
- Múltiples algoritmos de compresión (Snappy, GZIP, ZSTD, LZ4)

Para documentación detallada, consulta [Guía de Soporte de Parquet](docs/PARQUET.md).

## Limitaciones Conocidas

### Salida JSON (AUTOSAVE JSON y --format json)

Al generar datos como JSON, existen algunas limitaciones debido a cómo el driver gocql subyacente maneja el tipado dinámico:

#### Valores NULL
- **Problema**: Los valores NULL en columnas primitivas (int, boolean, text, etc.) aparecen como valores cero (`0`, `false`, `""`) en lugar de `null`
- **Causa**: El driver gocql devuelve valores cero para NULLs al escanear en tipos dinámicos (`interface{}`)
- **Solución alternativa**: Usa consultas `SELECT JSON` que devuelven JSON apropiado del lado del servidor de Cassandra

#### Tipos Definidos por el Usuario (UDTs)
- **Problema**: Las columnas UDT aparecen como objetos vacíos `{}` en la salida JSON
- **Causa**: El driver gocql no puede deserializar apropiadamente UDTs sin conocimiento en tiempo de compilación de su estructura
- **Solución alternativa**: Usa consultas `SELECT JSON` para serialización apropiada de UDT

#### Ejemplo
```sql
-- SELECT regular (tiene limitaciones)
SELECT * FROM users;
-- Devuelve: {"id": 1, "age": 0, "active": false}  -- age y active podrían ser NULL

-- Usando SELECT JSON (preserva tipos correctamente)
SELECT JSON * FROM users;
-- Devuelve: {"id": 1, "age": null, "active": null}  -- NULLs apropiadamente representados
```

**Nota**: Los tipos complejos (lists, sets, maps, vectors) se preservan apropiadamente en la salida JSON.

## Desarrollo

Para trabajar en `cqlai`, necesitarás Go (≥ 1.24).

#### Configuración

```bash
# Clonar el repositorio
git clone https://github.com/axonops/cqlai.git
cd cqlai

# Instalar dependencias
go mod download
```

#### Compilación

```bash
# Compilar un binario estándar
make build

# Compilar un binario de desarrollo con detección de condiciones de carrera
make build-dev
```

#### Ejecutar Pruebas y Linter

```bash
# Ejecutar todas las pruebas
make test

# Ejecutar pruebas con reporte de cobertura
make test-coverage

# Ejecutar el linter
make lint

# Ejecutar todas las verificaciones (formato, lint, pruebas)
make check
```


## Stack Tecnológico

- **Lenguaje:** Go
- **Framework TUI:** [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **Componentes TUI:** [Bubbles](https://github.com/charmbracelet/bubbles)
- **Estilos:** [Lip Gloss](https://github.com/charmbracelet/lipgloss)
- **Driver de Cassandra:** [gocql](https://github.com/gocql/gocql)

## Agradecimientos

CQLAI se basa en la fundación establecida por varios proyectos de código abierto, particularmente Apache Cassandra. Extendemos nuestro sincero agradecimiento a la comunidad de Apache Cassandra por su excelente trabajo y contribuciones al campo de las bases de datos distribuidas.

Apache Cassandra es un sistema de gestión de bases de datos NoSQL de código abierto y gratuito, distribuido, de almacén de columnas anchas, diseñado para manejar grandes cantidades de datos en muchos servidores commodity, proporcionando alta disponibilidad sin ningún punto único de fallo.

### Recursos de Apache Cassandra

- **Sitio Web Oficial**: [cassandra.apache.org](https://cassandra.apache.org/)
- **Código Fuente**: Disponible en [GitHub](https://github.com/apache/cassandra) o en el repositorio Git de Apache en `gitbox.apache.org/repos/asf/cassandra.git`
- **Documentación**: Guías y referencias completas disponibles en el [sitio web de Apache Cassandra](https://cassandra.apache.org/)

CQLAI incorpora y extiende funcionalidades de varias herramientas y utilidades de Cassandra, mejorándolas para proporcionar una experiencia de terminal moderna y eficiente para desarrolladores y DBAs de Cassandra.

Animamos a los usuarios a explorar y contribuir al proyecto principal de Apache Cassandra, así como a proporcionar comentarios y sugerencias para CQLAI a través de nuestras páginas de [discusiones de GitHub](https://github.com/axonops/cqlai/discussions) y [problemas](https://github.com/axonops/cqlai/issues).

## Comunidad y Soporte

### Participa
- **Comparte Ideas**: Visita nuestras [Discusiones de GitHub](https://github.com/axonops/cqlai/discussions) para proponer nuevas funciones
- **Reporta Problemas**: ¿Encontraste un error? [Abre un problema](https://github.com/axonops/cqlai/issues/new/choose)
- **Contribuye**: ¡Damos la bienvenida a pull requests! Consulta [CONTRIBUTING.md](CONTRIBUTING.md) para las pautas
- **Danos una Estrella**: Si encuentras útil CQLAI, ¡por favor dale una estrella a nuestro repositorio!

### Mantente Conectado
- **Sitio Web**: [axonops.com](https://axonops.com)
- **Contacto**: Visita nuestro sitio web para opciones de soporte

## Licencia

Este proyecto está licenciado bajo la licencia Apache 2.0. Consulta el archivo [LICENSE](LICENSE) para más detalles.

Las licencias de dependencias de terceros están disponibles en el directorio [THIRD-PARTY-LICENSES](THIRD-PARTY-LICENSES/). Para regenerar las atribuciones de licencia, ejecuta `make licenses`.

## Avisos Legales

*Este proyecto puede contener marcas registradas o logotipos de proyectos, productos o servicios. El uso de marcas registradas o logotipos de terceros está sujeto a las políticas de dichos terceros.*

- **AxonOps** es una marca registrada de AxonOps Limited.
- **Apache**, **Apache Cassandra**, **Cassandra**, **Apache Spark**, **Spark**, **Apache TinkerPop**, **TinkerPop**, **Apache Kafka** y **Kafka** son marcas registradas o marcas comerciales de Apache Software Foundation o sus subsidiarias en Canadá, Estados Unidos y/u otros países.
- **DataStax** es una marca registrada de DataStax, Inc. y sus subsidiarias en Estados Unidos y/u otros países.

---

<div align="center">
  <p>Hecho con  por el equipo de <a href="https://axonops.com">AxonOps</a></p>
</div>
