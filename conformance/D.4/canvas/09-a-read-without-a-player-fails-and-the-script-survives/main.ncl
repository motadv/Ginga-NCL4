<?xml version="1.0" encoding="UTF-8"?>
<ncl id="canvasRead" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="r" left="20" top="200" width="200" height="100"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  </head>
  <body>
    <port id="p" component="lua"/>
    <media id="lua" src="scripts/main.lua" descriptor="d">
      <property name="probe"/>
      <property name="read"/>
    </media>
  </body>
</ncl>
