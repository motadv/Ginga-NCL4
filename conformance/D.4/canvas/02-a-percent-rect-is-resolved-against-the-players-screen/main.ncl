<?xml version="1.0" encoding="UTF-8"?>
<ncl id="canvas" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="r" left="10%" top="0" width="50%" height="50%"/></regionBase>
    <descriptorBase><descriptor id="d" region="r"/></descriptorBase>
  </head>
  <body>
    <port id="p" component="lua"/>
    <media id="lua" src="scripts/main.lua" descriptor="d"><property name="seen"/><property name="height" value="25.1%"/></media>
  </body>
</ncl>
