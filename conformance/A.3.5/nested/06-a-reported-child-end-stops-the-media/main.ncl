<?xml version="1.0" encoding="UTF-8"?>
<!-- A report of the child's last media ending stops the child body, and the embedding media with it,
     in the parent's Reaction (A.4.4 p.187, A.4.2.9 p.182, ADR nested-ncl-documents). -->
<ncl id="nestedReported" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase><region id="screen" left="0%" top="0%" width="100%" height="100%" zIndex="1" /></regionBase>
    <descriptorBase><descriptor id="media" region="screen" /></descriptorBase>
  </head>
  <body id="main">
    <port id="pDocument" component="document" />
    <media id="document" src="child.ncl" descriptor="media" />
  </body>
</ncl>
