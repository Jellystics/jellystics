---
title: Análisis
description: "Cómo se ve: finalización, maratones, pausas, ritmo semanal, duración de las sesiones, reanudaciones, revisionados, géneros e intros saltadas."
---

Análisis responde a **«¿cómo ve la gente?»**, no a «¿cuánto?». ¿Terminan lo que empiezan? ¿Hacen maratones? ¿Cuándo ven
películas y cuándo escuchan música? Todas las tarjetas siguen el selector de periodo y tienen un botón **CSV**.

![Página Análisis](shot:insights "Análisis de los últimos 90 días: distribución de finalización, maratones, ritmo semanal.")

## Distribución de finalización

*Vistas por % alcanzado · el pico al 100 % = terminadas.* Cada visionado se coloca en un tramo del 10 % según hasta
dónde llegó (una persona × un título × un día, como en todo Jellystics). Lo habitual son dos picos:

- una barra alta en **90–100 %**: quienes terminaron;
- una barra en **0–10 %**: quienes abrieron algo y se fueron.

Una zona central plana es buena señal: poca gente abandona a mitad.

## Vistas terminadas por tipo

La parte de los visionados que llegaron al 90 % o más, para películas, series y música. Las series suelen puntuar más
alto que las películas (los episodios son cortos); la música suele quedar por debajo (se salta).

## Maratones

Las 10 series con más **días de maratón**: días en los que una persona vio **3 o más episodios distintos** de la misma
serie. También se muestra el número de personas implicadas. Haz clic en una serie para abrirla.

## Pausas

*Tiempo en pausa / tiempo visto.* Los 10 títulos con la mayor proporción de tiempo en pausa respecto al tiempo visto,
con el número de pausas. Una película de 2 horas pausada 40 minutos en total tiene una proporción del 33 %. Las pausas
largas son típicas del contenido infantil y de las películas vistas durante la cena.

## Ritmo semanal

Vistas por día de la semana y hora del día, en la zona horaria del servidor. Cuanto más oscura es la celda, más vistas
empezaron en ese momento. Sirve para planificar el mantenimiento: reinicia Jellyfin cuando la cuadrícula está vacía.

## Duración de las sesiones

Cuánto duran las vistas, sin contar los falsos inicios, en tramos de **< 1 min** a **> 2 h**, con la **mediana** (la
mitad de las vistas son más cortas). Una mediana de unos 45 min en un servidor con muchas series es normal; una mediana
de 5 min en películas merece un vistazo.

## Reanudadas vs desde el inicio

*Vistas empezadas a 30 s o más del inicio del título.* **Desde el inicio** frente a **Reanudada**, con la **Parte
reanudada**. Una parte alta significa que la gente suele ver los títulos en varias veces.

## Revisionados

*Contenidos vistos varias veces por la misma persona.* Para películas y episodios, un revisionado es una vista en dos o
más días distintos; para las pistas, dos o más vistas. Los 10 primeros, con quién los revisionó más (**Por**) y el
número de vistas.

## Géneros en el tiempo

*Horas por mes · top 3 + otros.* Los tres géneros más vistos, y **Otros** para el resto. Cada reproducción cuenta solo
para el primer género de su título, así que nada se cuenta dos veces; las reproducciones de títulos sin género quedan
fuera.

## Momentos del día por tipo

*Vistas por hora local*, una línea por tipo: películas, series y música rara vez tienen su pico a las mismas horas.
Sirve para ver, por ejemplo, si la música se escucha durante el día y las películas a última hora de la tarde.

## Intros más saltadas

Solo con el [plugin](/docs/plugin/overview). Las series cuyos episodios se saltan hacia delante con más frecuencia
justo después del inicio, lo que probablemente corresponde a la intro: un salto hacia delante de 10 s al 15 % de la
duración (3 min como máximo) en una reproducción empezada desde el principio. El subtítulo indica cuántas
reproducciones de episodios midió el plugin.

::: note Solo se muestra con datos del plugin
La tarjeta aparece en cuanto el plugin ha registrado reproducciones de episodios. Cuando los datos del plugin empiezan
dentro del periodo seleccionado, una nota indica la primera fecha: las reproducciones anteriores no se cuentan.
:::

## Consejos

- Reduce el periodo a **Últimos 7 días** alrededor de unas vacaciones para ver cómo cambia el ritmo.
- Compara la **Distribución de finalización** antes y después de cambiar una aplicación cliente: una barra de 0–10 %
  que crece suele indicar errores de reproducción.

## Siguientes pasos

::: cards
- [Descubrir](/docs/dashboard/discover) Lo que nunca se ve, o se abandona a mitad.
- [Glosario](/docs/help/glossary) Maratón, revisionado, reanudación y finalización, definidos.
:::
