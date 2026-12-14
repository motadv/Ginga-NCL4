<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
  </head>
  <body id="main">
    <context id="home">
      <media id="show" src="show.mp4"/>
    </context>
    <switch id="first">
      <defaultComponent component="s"/>
      <media id="s" refer="show" instance="instSame">
        <property name="visible" value="false"/>
      </media>
    </switch>
    <context id="early">
      <media id="e" refer="show" instance="instSame">
        <property name="transparency" value="0.5"/>
        <property name="visible" value="true"/>
      </media>
    </context>
    <media id="late" refer="show" instance="instSame">
      <property name="transparency" value="0.2"/>
    </media>
  </body>
</ncl>
