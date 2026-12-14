<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="rg" left="1%" top="2%" right="3%" bottom="4%" width="50%" height="60%"/>
    </regionBase>
    <descriptorBase>
      <descriptor id="d" region="rg"/>
    </descriptorBase>
  </head>
  <body id="main">
    <port id="p" component="m"/>
    <media id="m" src="m.png" descriptor="d">
      <property name="left"/>
      <property name="top"/>
      <property name="right"/>
      <property name="bottom"/>
      <property name="width"/>
      <property name="height"/>
    </media>
  </body>
</ncl>
