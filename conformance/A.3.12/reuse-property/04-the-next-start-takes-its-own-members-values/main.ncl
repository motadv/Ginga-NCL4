<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
  </head>
  <body id="main">
    <media id="show" src="show.mp4">
      <property name="zIndex" value="1"/>
    </media>
    <context id="inA">
      <media id="a" refer="show" instance="instSame">
        <property name="zIndex" value="3"/>
        <property name="transparency" value="0.5"/>
      </media>
    </context>
    <context id="inB">
      <media id="b" refer="show" instance="instSame">
        <property name="transparency" value="0.8"/>
        <property name="visible" value="false"/>
      </media>
    </context>
    <context id="gradA">
      <media id="ga" refer="show" instance="gradSame">
        <property name="soundLevel" value="0"/>
      </media>
    </context>
    <context id="gradB">
      <media id="gb" refer="show" instance="gradSame">
        <property name="bounds" value="0,0,10,10"/>
      </media>
    </context>
  </body>
</ncl>
