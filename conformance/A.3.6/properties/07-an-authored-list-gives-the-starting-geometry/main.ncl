<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="rg" left="0%" top="0%" width="100%" height="100%"/>
    </regionBase>
    <descriptorBase>
      <descriptor id="d" region="rg"/>
      <descriptor id="dBounds" region="rg">
        <descriptorParam name="left" value="5%"/>
        <descriptorParam name="bounds" value="10%,20%,30%,40%"/>
      </descriptor>
    </descriptorBase>
  </head>
  <body id="main">
    <media id="prop" src="p.png" descriptor="d">
      <property name="bounds" value="10%,20%,30%,40%"/>
      <property name="top" value="15%"/>
    </media>
    <media id="param" src="q.png" descriptor="dBounds"/>
    <media id="loc" src="r.png" descriptor="dBounds">
      <property name="left"/>
      <property name="location" value="50%,60%"/>
    </media>
  </body>
</ncl>
