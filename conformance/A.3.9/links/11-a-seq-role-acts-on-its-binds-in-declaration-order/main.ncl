<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginSetEach">
        <connectorParam name="v"/>
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="$v" max="unbounded" qualifier="seq"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="up" type="video/mp4"><property name="level" value="0"/></media>
    <media id="down" type="video/mp4"><property name="level" value="0"/></media>
    <link xconnector="onBeginSetEach">
      <bind role="onBegin" component="go"/>
      <bind role="set" component="up" interface="level"><bindParam name="v" value="1"/></bind>
      <bind role="set" component="up" interface="level"><bindParam name="v" value="2"/></bind>
      <bind role="set" component="up" interface="level"><bindParam name="v" value="3"/></bind>
      <bind role="set" component="down" interface="level"><bindParam name="v" value="3"/></bind>
      <bind role="set" component="down" interface="level"><bindParam name="v" value="2"/></bind>
      <bind role="set" component="down" interface="level"><bindParam name="v" value="1"/></bind>
    </link>
  </body>
</ncl>
