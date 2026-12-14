<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onBeginStartAfter">
        <connectorParam name="d"/>
        <simpleCondition role="onBegin"/>
        <simpleAction role="start" delay="$d" max="unbounded" qualifier="seq"/>
      </causalConnector>
      <causalConnector id="onBeginSetTo">
        <connectorParam name="v"/>
        <simpleCondition role="onBegin"/>
        <simpleAction role="set" value="$v" max="unbounded" qualifier="seq"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="go" src="a.mp4"/>
    <media id="byLink" src="card.png"/>
    <media id="byBind" src="card.png"/>
    <media id="linkValue" type="video/mp4"><property name="level" value="0"/></media>
    <media id="bindValue" type="video/mp4"><property name="level" value="0"/></media>
    <link xconnector="onBeginStartAfter">
      <linkParam name="d" value="1s"/>
      <bind role="onBegin" component="go"/>
      <bind role="start" component="byLink"/>
      <bind role="start" component="byBind"><bindParam name="d" value="3s"/></bind>
    </link>
    <link xconnector="onBeginSetTo">
      <linkParam name="v" value="5"/>
      <bind role="onBegin" component="go"/>
      <bind role="set" component="linkValue" interface="level"/>
      <bind role="set" component="bindValue" interface="level"><bindParam name="v" value="9"/></bind>
    </link>
  </body>
</ncl>
