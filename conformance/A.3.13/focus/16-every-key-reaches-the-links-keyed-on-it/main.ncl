<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onSelectionStart">
        <connectorParam name="key"/>
        <simpleCondition role="onSelection" key="$key"/>
        <simpleAction role="start"/>
      </causalConnector>
      <causalConnector id="onAnySelectionStart">
        <simpleCondition role="onSelection"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main"><port id="pvideo" component="video"/>
    <media id="video" src="v.mp4"/>
    <media id="asleep" src="a.png"/>
    <media id="onRed" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="video"><bindParam name="key" value="RED"/></bind>
      <bind role="start" component="onRed"/>
    </link>
    <media id="onBack" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="video"><bindParam name="key" value="BACK"/></bind>
      <bind role="start" component="onBack"/>
    </link>
    <media id="onSeven" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="video"><bindParam name="key" value="7"/></bind>
      <bind role="start" component="onSeven"/>
    </link>
    <media id="onEnter" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="video"><bindParam name="key" value="ENTER"/></bind>
      <bind role="start" component="onEnter"/>
    </link>
    <media id="onUp" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="video"><bindParam name="key" value="CURSOR_UP"/></bind>
      <bind role="start" component="onUp"/>
    </link>
    <media id="onGreen" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="video"><bindParam name="key" value="GREEN"/></bind>
      <bind role="start" component="onGreen"/>
    </link>
    <media id="onBlue" src="card.png"/>
    <link xconnector="onSelectionStart">
      <bind role="onSelection" component="asleep"><bindParam name="key" value="BLUE"/></bind>
      <bind role="start" component="onBlue"/>
    </link>
    <media id="onAny" src="card.png"/>
    <link xconnector="onAnySelectionStart">
      <bind role="onSelection" component="video"></bind>
      <bind role="start" component="onAny"/>
    </link>
  </body>
</ncl>
