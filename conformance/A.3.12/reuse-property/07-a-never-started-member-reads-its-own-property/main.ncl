<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="r" left="10%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  </head>
  <body id="main">
    <media id="a" src="a.png" descriptor="d"/>
    <context id="inB">
      <media id="b" refer="a" instance="instSame">
        <property name="left" value="20%"/>
      </media>
    </context>
  </body>
</ncl>
