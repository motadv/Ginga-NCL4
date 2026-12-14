<?xml version="1.0" encoding="UTF-8"?>
<ncl id="child" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="outer" left="10%" top="10%" width="80%" height="80%">
        <region id="inner" left="50%" top="0%" width="50%" height="25%" zIndex="1" />
      </region>
    </regionBase>
    <descriptorBase>
      <descriptor id="media" region="inner" />
    </descriptorBase>
  </head>
  <body id="childBody">
    <port id="pVideo" component="video" />
    <media id="video" src="video.png" descriptor="media" />
  </body>
</ncl>
