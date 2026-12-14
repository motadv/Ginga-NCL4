<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <descriptorBase><descriptor id="dBtn" focusIndex="1"/></descriptorBase>
  </head>
  <body id="main">
    <port id="pAgain" component="again"/>
    <context id="menu">
      <port id="pBtn" component="btn"/>
      <media id="btn" src="btn.png" descriptor="dBtn"/>
    </context>
    <context id="again">
      <port id="pMenuAgain" component="menuAgain"/>
      <context id="menuAgain" refer="menu"/>
    </context>
  </body>
</ncl>
