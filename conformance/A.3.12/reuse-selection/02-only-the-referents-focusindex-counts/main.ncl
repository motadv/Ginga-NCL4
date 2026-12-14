<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="dFocus" focusIndex="2"/>
    </descriptorBase>
  </head>
  <body id="main">
    <media id="show" src="show.mp4"/>
    <context id="inA">
      <media id="a" refer="show" instance="instSame" descriptor="dFocus">
        <property name="focusIndex" value="2"/>
      </media>
    </context>
  </body>
</ncl>
