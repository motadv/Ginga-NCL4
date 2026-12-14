<?xml version="1.0" encoding="UTF-8"?>
<!--
  WARN example: xmlns is an unrecognized profile URI.
  Result: warning "unrecognized xmlns, defaulting to MainDTVProfile", but no errors.
  The NCL structure itself is valid.
-->
<ncl id="unknownProfileApp" xmlns="http://www.ginga.org.br/ncl/UnknownProfile">
  <head>
    <regionBase>
      <region id="r1" width="100%" height="100%" zIndex="1"/>
    </regionBase>
    <descriptorBase>
      <descriptor id="d1" region="r1"/>
    </descriptorBase>
  </head>

  <body>
    <media id="video" src="media/clip.mp4" descriptor="d1"/>
  </body>
</ncl>
