<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetToAfter">
        <connectorParam name="v"/>
        <connectorParam name="d"/>
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="$v" delay="$d" max="unbounded" qualifier="seq"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="reordered" type="video/mp4"><property name="level" value="0"/></media>
    <media id="tied" type="video/mp4"><property name="level" value="0"/></media>
    <link xconnector="onBeginSetToAfter">
      <bind role="onBegin" component="go"/>
      <bind role="set" component="reordered" interface="level"><bindParam name="v" value="1"/><bindParam name="d" value="2s"/></bind>
      <bind role="set" component="reordered" interface="level"><bindParam name="v" value="2"/><bindParam name="d" value="1s"/></bind>
      <bind role="set" component="tied" interface="level"><bindParam name="v" value="1"/><bindParam name="d" value="1s"/></bind>
      <bind role="set" component="tied" interface="level"><bindParam name="v" value="2"/><bindParam name="d" value="1s"/></bind>
    </link>
  </body>
</ncl>
