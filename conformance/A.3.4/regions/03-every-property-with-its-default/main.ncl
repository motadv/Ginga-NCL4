<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="rg" left="10%" top="20" width="50%" height="40%" zIndex="2"/>
      <region id="rgRB" right="10%" bottom="30" width="50%" height="100"/>
    </regionBase>
    <descriptorBase>
      <descriptor id="d" region="rg">
        <descriptorParam name="transparency" value="30%"/>
        <descriptorParam name="zIndex" value="4"/>
        <descriptorParam name="left" value="5%"/>
      </descriptor>
      <descriptor id="dRB" region="rgRB"/>
    </descriptorBase>
  </head>
  <body id="main">
    <port id="p" component="v"/>
    <media id="v" src="v.mp4" descriptor="d">
      <property name="zIndex" value="7"/>
      <property name="visible" value="false"/>
      <property name="soundLevel" value="0.25"/>
    </media>
    <media id="folded" src="f.png" descriptor="dRB"/>
    <media id="bare" src="b.png"/>
  </body>
</ncl>
