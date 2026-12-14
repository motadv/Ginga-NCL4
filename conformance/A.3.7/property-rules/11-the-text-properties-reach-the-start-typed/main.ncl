<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase>
      <descriptor id="d"><descriptorParam name="style" value="./css/../css/text.css"/></descriptor>
    </descriptorBase>
  </head>
  <body id="main">
    <port id="p1" component="bare"/>
    <port id="p2" component="styled"/>
    <media id="bare" src="bare.txt"/>
    <media id="styled" src="styled.txt" descriptor="d">
      <property name="fontFamily" value="'Tiresias', sans-serif"/>
      <property name="fontSize" value="30px"/>
      <property name="fontWeight" value="bold"/>
      <property name="fontColor" value="navy"/>
      <property name="background" value="#102030"/>
    </media>
  </body>
</ncl>
