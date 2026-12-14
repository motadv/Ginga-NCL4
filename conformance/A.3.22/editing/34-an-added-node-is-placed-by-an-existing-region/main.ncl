<?xml version="1.0" encoding="UTF-8"?>
<ncl id="editing" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="screen" left="10%" top="0%" width="80%" height="100%">
        <region id="corner" left="50%" top="50%" width="50%" height="50%" zIndex="1" />
      </region>
    </regionBase>
    <descriptorBase>
      <descriptor id="inCorner" region="corner" />
    </descriptorBase>
  </head>
  <body>
    <port id="pBox" component="box"/>
    <media id="box" src="box.png" descriptor="inCorner"/>
  </body>
</ncl>
