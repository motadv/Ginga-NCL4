<?xml version="1.0" encoding="UTF-8"?>
<!-- The Nested document of the case: its body and port are what the embedding media presents (A.3.5 p.112). -->
<ncl id="child" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="inner" left="10%" top="10%" width="80%" height="80%" zIndex="1" />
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
