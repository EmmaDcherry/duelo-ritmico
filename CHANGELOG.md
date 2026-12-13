# Cambios

## v1.7.0
- **Importador de canciones MIDI**: nueva pestaña **Música** en el menú.
  - Carga uno o varios `.mid` hechos en BeepBox, LMMS o cualquier programa.
  - El juego los toca con sus sonidos: la pista de melodía se convierte en tus flechas
    (con acordes = varias flechas, notas largas = flechas para mantener), el bajo y la
    batería (canal 10) suenan de fondo y el rival canta el primer compás de cada frase.
  - Inbloqueables, trampas y flechas del campo se colocan solos; los inbloqueables usan los
    huecos de medio compás al final de las frases.
  - Eliges qué pista es la melodía y contra qué rival suena (o contra todos).
  - «Escuchar» la toca como en un ataque. Cada ataque sigue la canción donde se quedó.
  - Se guardan en tu equipo.
- **Banshee con sprites nuevos** (dibujos aportados por EmmaDcherry), animada:
  - flota, respira y se balancea, con un eco fantasmal y un aura morada;
  - cuando canta sus notas alterna al azar la garra con llama y la calavera;
  - al cargar un inbloqueable lanza la calavera, y al recibir daño se retuerce;
  - al gritar usa la pose del grito: la cabeza se le hace enorme, tiembla y salen ondas moradas.
- **Duende de ¡Tamaulipas! con sprites nuevos** (dibujos aportados por EmmaDcherry):
  entra corriendo, en cada ráfaga dispara con una pose al azar (de pie, agachado o avanzando)
  con fogonazo y retroceso, entre ráfagas el fogonazo se apaga, y se va volando al cielo
  disparando hacia arriba.
- **Canción de ejemplo original «Choque de aceros»** (160 BPM, 16 compases, 4 pistas):
  se carga desde el menú y va en la carpeta `ejemplos/` de los zips, con la guía
  `COMO-HACER-CANCIONES.txt`.

## v1.6.0
- **Nuevo sprite de la caballera** (dibujos aportados por EmmaDcherry), con 5 poses:
  - En reposo está en guardia.
  - Con un parry perfecto usa la pose de parry (la espada cruzada con chispas).
  - Con cualquier otra flecha, y al atacar, usa al azar una de las 3 de ataque (estocada, tajo
    por arriba, tajo horizontal), sin repetir la anterior.
- «Gata bajo la lluvia» ahora canta el audio **completo** (hasta 40 s) y solo se desvanece si
  hay que cortarlo.

## v1.5.0
- **Nueva invocación «Gata bajo la lluvia»** (1 por duelo). El menú del turno ahora tiene
  «Invocaciones», con ¡Tamaulipas! y esta.
  - El escenario se apaga y empieza a llover; tres reflectores barren el escenario y se
    cierran sobre la cantante, que aparece delante de tu personaje.
  - Canta alternando al azar sus 4 poses y lanza 6 notas tristes al rival:
    6d6 con crítico (se duplican los dados: 12d6) de daño psíquico.
  - Al terminar se va con un **¡PUFF!** de humo.
  - El rival queda en **Depresión** hasta el final del duelo: una nube de lluvia lo sigue,
    tira sus salvaciones con desventaja y tú le atacas con ventaja.
  - Si está en Depresión y le queda un 25 % de vida o menos, cada ronda tira Sabiduría
    (CD 15, con desventaja): si falla, **se desuscribe del duelo** y se va. Ganas.
- Su audio es tu propio archivo, no viene con el juego: menú (Esc) > Voces > «Gata bajo la
  lluvia», con opción de empezar en el segundo que quieras. También vale un gata.mp3 junto al
  juego, y el lanzador busca cualquier audio con «gata» en el nombre en Documentos, Música,
  Descargas y Escritorio. Sin audio, canta 8 s con voz sintetizada.
- Nueva pestaña **Créditos** en el menú.

## v1.4.2
- El audio de la invocación ahora suena sin hacer nada: si no lo cargaste en el menú ni hay
  un tamaulipas.mp3 junto al juego, se descarga del repositorio del juego (hace falta internet).
- El lanzador (exe / linux) también busca tamaulipas.mp3 en Escritorio, Descargas y Música
  (o en una carpeta «tamaulipas» dentro de ellas), además de junto al ejecutable.
- Si el audio no se puede reproducir o el volumen General/Efectos está en 0, la pestaña
  Voces lo dice.

## v1.4.1
- El audio de la invocación se puede dejar como archivo **tamaulipas.mp3** en la misma carpeta
  que el juego (junto a DueloRitmico.exe, DueloRitmico-linux o DueloRitmico.html) y se usa
  solo, sin cargarlo desde el menú. El que cargues en el menú tiene prioridad.
- El audio no va dentro de las versiones publicadas: cada quien pone el suyo.

## v1.4.0
- **Invocación especial «¡Tamaulipas!»** (1 por duelo, para cualquier personaje): un duende
  alto, flaco y verde, con turbante y capa blancos y una ametralladora, entra corriendo
  por la izquierda, se planta delante de ti, dispara 9 ráfagas (9d4 en total) y sale
  volando al cielo. Es **daño verdadero**: ignora inmunidades y resistencias.
- Las ráfagas se reparten a lo largo de lo que dure el **audio de la invocación**, que
  puedes cargar en el menú → Voces (de 2,5 a 20 s). Se guarda solo en tu equipo y no
  forma parte del juego publicado. Sin audio, dispara 4 s.

## v1.3.0
- **Juez Osario ahora es el jefe final** (PV 95, CA 16): tres ataques (Objeción 20 s,
  Sentencia 30 s y Veredicto final 1 min), con muchas más flechas, acordes, trampas y
  martillazos que los demás jefes.
- Canción original de jefe final: rock duro y rápido (170–205 BPM), menor armónica y
  frigia dominante. El juez canta con voz grave.
- **Mazo:** el juez levanta el mazo durante la carga roja y golpea con una onda y
  «¡ORDEN!»; mientras canta da golpecitos.
- **Aturdimiento por martillazo:** si no lo esquivas, destello blanco, visión doble,
  pantalla gris y borrosa, estrellas sobre tu personaje y un pitido. Salvación de
  Constitución CD 15: 2,5 s si la pasas, 4,5 s si no.

## v1.2.0
- **Personajes jugables:** eliges tu personaje en el menú (pestaña Duelo).
- Nuevo personaje original, **Ren Kurogane, el Ronin de traje** (PV 72, CA 15): traje negro,
  corbata roja, katana y pistolas.
  - Ataques: Katana (1d10+4), Pistola (1d10+2, +8 para impactar) y Pistolas dobles
    (2 disparos de 1d8+1, cada uno con su tirada).
  - Al **bloquear** corta con la katana; con **parry perfecto** dispara con la pistola
    (el daño devuelto sigue las reglas del parry).
  - **Técnicas de ki** (2 por duelo): Ráfaga de disparos (5 disparos, 1d6+1) y Ráfaga de
    cortes (5 cortes de katana, 1d8+3), cada golpe con su tirada de ataque.
  - Tiene su propia voz, más grave que la del caballero.

## v1.1.0
- **Todos cantan:** tu caballero canta tus notas y cada rival canta las suyas con su
  propia voz (gólem grave, duende agudo y nasal, juez robótico de chiptune, muñeco
  brillante de J-pop, banshee fantasmal). El instrumento del estilo acompaña por debajo.
- **Grito de la Banshee:** la cabeza y la boca se hacen enormes, salen ondas y la
  pantalla tiembla. Se ve por encima de las flechas.
- **Controles editables** (menú → Controles): dos teclas por acción para las cuatro
  flechas, esquivar, devolver flecha y pausa. Se guardan en tu equipo.
- **Hechizos** (en tu turno, opción 3): Rayo y Bola de fuego (8d6, salvación de
  Destreza para la mitad, espacio de nivel 3) y Proyectil mágico (3 dardos de 1d4+1
  que nunca fallan, espacio de nivel 1). Espacios por duelo: 2 de nivel 1 y 1 de nivel 3.
  El gólem resiste el fuego; la banshee resiste el fuego y el rayo.
- Pestaña **Voces**: las muestras de voz se pueden cargar para tu personaje o para el rival.

## v1.0.0
Primera versión en el repositorio.

- Duelo por turnos con dados de D&D (ataque d20 contra CA, tiradas de daño).
- Bloquear o Esquivar convierte el ataque enemigo en una secuencia rítmica: 10–20 s
  para enemigos normales, 1 min para jefes pesados. Dificultades Hard e Impossible.
- Bloqueo exacto = parry (0 daño) que devuelve la mitad del daño al jefe; si el jefe
  supera su salvación, solo un cuarto (tope del 25 % de su vida por ataque).
- Música y secuencias aleatorias en cada ataque, por estilo: jazz-rock, metal,
  chiptune, J-pop y gótico.
- Rivales: Duende Afilado, Gólem de Ruinas, Juez Osario, Banshee del Páramo y
  Muñeco de práctica.
- El enemigo tiene su propio carril: canta el primer compás de cada frase y siempre
  acierta en perfecto.
- Flechas oscuras trampa: veneno o sangrado acumulable (1 de daño por segundo, 10 s).
- Inbloqueables con carga roja en los silencios de la melodía: se esquivan con Espacio.
- Grito de la Banshee: si no lo esquivas, la pantalla queda negra y borrosa 3–5 s.
- Flechas que cruzan el campo: Espacio para esquivar, Shift derecho en perfecto para
  devolverlas (el gólem y la banshee son inmunes).
- Varias flechas a la vez (acordes) en dificultades altas.
- Menú de pausa: rival, dificultad, velocidad, downscroll/upscroll, offsets de audio
  y visual, ventanas de acierto, calibración, volumen por partes y voz de la Banshee.
- Ejecutables: `DueloRitmico.exe` (Windows) y `DueloRitmico-linux`.
