---
title: Páginas de películas, series y música
description: Qué muestra la página de una película, una serie, un episodio, un artista, un álbum y una pista, y cómo leer cada gráfico.
---

Cada título tiene su propia página. Responde a **«¿se ve este título, quién lo ve, hasta el final y cómo?»**. Ábrela
desde una biblioteca, un gráfico, el historial o con <kbd>Ctrl</kbd> <kbd>K</kbd>.

Todas las páginas de medios siguen el selector de periodo. Los filtros de tipo y de biblioteca no se aplican: la página
ya trata de un solo título.

## Película

![Página de película](shot:movie "Una página de película: indicadores, embudo de finalización, dónde se detiene la gente, sesiones y espectadores.")

### Indicadores

| Indicador | Significado |
|---|---|
| **Vistas** | Vistas del periodo, con el número de clics debajo. |
| **Espectadores** | Personas distintas, con su tiempo de reproducción total. |
| **Vistas terminadas** | Parte de las vistas que llegaron hasta el final (ver más abajo), con *«12 de 15 vistas»*. |
| **Transcodificado** | Parte de las reproducciones que el servidor tuvo que recodificar. |

**Vistas terminadas** usa el «reproducido hasta el final» del propio Jellyfin cuando el [plugin](/docs/plugin/overview)
registró la reproducción (películas y episodios de 5 minutos o más). En los demás casos, una vista está terminada cuando
se detuvo al 90 % de la duración o más tarde. La nota bajo el indicador dice cuántas vistas se midieron y cuántas se
estimaron.

### Embudo de finalización

Cuatro etapas, de izquierda a derecha:

1. **Clics**: todas las reproducciones iniciadas;
2. **Vistas (≥ 30 s)**: reproducciones con al menos 30 segundos vistos;
3. **Mitad alcanzada**: personas que pasaron del 50 %;
4. **Terminado (≥ 90 %)**: personas que llegaron al final.

Las dos últimas etapas cuentan *una persona × un día*: ver algo en dos veces el mismo día cuenta una sola vez. Una gran
caída entre **Clics** y **Vistas** indica falsos inicios (un archivo que falla, una pista de audio equivocada); una
caída entre **Mitad alcanzada** y **Terminado** significa que la gente abandona.

### Dónde se detiene la gente

La duración se divide en tramos iguales, y cada barra cuenta las vistas que se detuvieron en ese tramo. Un pico justo
al final es normal (créditos finales). Un pico al 20 % en una película de terror cuenta su propia historia.

### Sesiones para terminar la película

*¿Una película se ve de una sentada?* Para cada visionado terminado en el periodo: **1 vez**, **2 veces**, **3 veces**
o **4 +** sesiones desde la última vez que esa persona la terminó. Las sesiones anteriores pueden ser previas al
periodo.

### Marcado como visto

Solo con el plugin: quién marcó la película como vista **A mano**, al **Fin de reproducción**, u **Otro** (una
importación, una aplicación externa), y quién la volvió a poner como «no vista». Útil para detectar títulos marcados
como vistos sin ninguna vista registrada.

### Pestañas Espectadores e Historial

**Espectadores** muestra cada persona con sus vistas, su mejor finalización y la fecha de su último visionado.
**Historial** muestra las reproducciones de esta película.

## Serie

![Página de serie](shot:series "Una página de serie: retención por episodio, maratones y la pestaña Episodios.")

### Indicadores

| Indicador | Significado |
|---|---|
| **Tiempo de reproducción** | Todos los episodios juntos. |
| **Vistas** | Vistas de episodios, con el número de espectadores. |
| **Clics** | Reproducciones de episodios iniciadas, con la parte de clics sin vista. |
| **Retención** | Espectadores del último episodio ÷ espectadores del T1E1 (especiales excluidos). 40 % significa que 4 de cada 10 personas que empezaron la serie llegaron al último episodio. |
| **Maratones** | Días en los que una persona vio **3 o más episodios distintos** de esta serie. |

### Retención por episodio

Una barra por episodio, en orden: cuántas personas distintas lo vieron. Un descenso lento es normal; un desplome tras
un episodio marca el punto en el que la serie perdió a su público. **Haz clic en una barra** para abrir el episodio.

### Saltos hacia delante

Solo con el plugin: **Salto corto al inicio (probablemente la intro)**, **Reproducciones con un salto** y **Tiempo
saltado medio**. Un «salto corto al inicio» es un salto hacia delante de 10 s al 15 % de la duración (3 min como
máximo) en una reproducción empezada desde el principio. El plugin mide cuánto se saltó, no dónde: es una estimación.

### Pestaña Episodios

Elige una temporada (o **Especiales**). Por episodio: **Vistas**, **Espectadores**, finalización media, **Abandonos**
(visionados detenidos antes del final) y saltos de intro con el plugin.

### Cadencia entre episodios

*¿Cuánto espera la gente antes del siguiente episodio?* Cada paso de un episodio al siguiente por la misma persona se
coloca en un tramo: **< 1 min** (reproducción automática), **1–15 min**, **15–60 min**, **mismo día**, **día
siguiente**, **2–7 d**, **> 7 d**. Si predomina «< 1 min», es un maratón.

### Retraso estreno → visionado

*¿Vistos al estrenarse o más tarde?* El tiempo entre la fecha de emisión del episodio y su primera vista: de
**< 24 h** a **> 1 año**. Los episodios sin fecha de emisión quedan fuera.

## Episodio

![Página de episodio](shot:episode "Una página de episodio, con los botones Anterior y Siguiente.")

Una página de episodio tiene botones **Anterior** y **Siguiente** (entre temporadas; los especiales solo enlazan con
otros especiales) y:

- **Vistas**, **Espectadores**, **Finalización media**, **Vistas terminadas** y **Pausas** (tiempo medio en pausa por
  vista);
- el **Embudo**;
- **Posiciones de parada**: el pico final son los créditos; un pico unos minutos antes del final suele marcar el
  inicio de los créditos;
- **Saltos hacia delante** y **Marcado como visto** con el plugin;
- **Quién lo vio**.

## Artista

![Página de artista](shot:artist "Una página de artista: pistas principales, álbumes y saltos según la hora.")

En música, una **escucha** es una reproducción de al menos 30 segundos, y un **salto** es una reproducción detenida
antes.

| Indicador | Significado |
|---|---|
| **Escuchas** | Escuchas del periodo. |
| **Tiempo de escucha** | Tiempo escuchado. |
| **Oyentes** | Personas distintas. |
| **Tasa de saltos** | Clics que nunca llegaron a ser una escucha ÷ clics. En las tablas de pistas, una tasa de saltos superior al 30 % aparece resaltada. |

**Pistas principales** muestra las pistas más reproducidas con sus saltos (*salto = clics − escuchas*); haz clic en
una fila para abrir el panel de la pista. **Álbumes** muestra cada álbum con sus pistas y escuchas. **Saltos según la
hora** responde a *¿se salta más en ciertos momentos?*

## Álbum y pistas

![Página de álbum](shot:album "Una página de álbum con sus pistas.")

| Indicador | Significado |
|---|---|
| **Escuchas** | Escuchas de las pistas del álbum. |
| **Escuchas completas** | Parte de las escuchas que llegaron al 90 % de la pista, con *«álbum completo: 3 veces»*: días en los que una persona escuchó todas las pistas del álbum. |
| **Oyentes** | Personas distintas. |
| **Tasa de saltos** | Como en la página de artista. |

**Pistas** muestra las pistas en orden con su duración, escuchas y saltos. **Haz clic en una fila** para abrir el
panel lateral de la pista: escuchas y clics, tasa de saltos, oyentes y **Últimas escuchas**. El panel está en la
dirección (`?track=…`), así que puedes compartirlo.

![Álbum con el panel de pista](shot:album-tracks "El panel lateral de la pista: escuchas, saltos, oyentes y últimas escuchas.")

## Consejos

- En una serie, compara **Retención por episodio** con **Cadencia entre episodios**: una serie vista sobre todo con
  menos de 1 minuto entre episodios y con una retención alta es una favorita para maratones.
- En una película, una parte alta de **Transcodificado** suele deberse a un solo cliente: abre el historial filtrado
  por esa película y por **Método: Transcodificación** para ver cuál.

## Siguientes pasos

::: cards
- [Usuarios](/docs/dashboard/users) El mismo nivel de detalle, por persona.
- [Glosario](/docs/help/glossary) Embudo, retención, maratón, tasa de saltos y los demás términos.
:::
