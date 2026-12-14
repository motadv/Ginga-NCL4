<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <connectorBase>
      <causalConnector id="onEndAttributionStart">
        <simpleCondition role="onEndAttribution" eventType="attribution" transition="stops"/>
        <simpleAction role="start"/>
      </causalConnector>
    </connectorBase>
  </head>
  <body id="main">
    <media id="m" src="m.png"><property name="background"/><property name="fontColor"/><property name="fit"/><property name="scroll"/><property name="fontStyle"/><property name="fontVariant"/><property name="fontWeight"/><property name="reusePlayer"/><property name="playerLife"/><property name="fontFamily" value="Tiresias"/><property name="fontSize" value="10px"/><property name="style" value="a.css"/></media>
    <media id="m_background" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="background"/>
      <bind role="start" component="m_background"/>
    </link>
    <media id="m_fontColor" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="fontColor"/>
      <bind role="start" component="m_fontColor"/>
    </link>
    <media id="m_fit" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="fit"/>
      <bind role="start" component="m_fit"/>
    </link>
    <media id="m_scroll" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="scroll"/>
      <bind role="start" component="m_scroll"/>
    </link>
    <media id="m_fontStyle" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="fontStyle"/>
      <bind role="start" component="m_fontStyle"/>
    </link>
    <media id="m_fontVariant" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="fontVariant"/>
      <bind role="start" component="m_fontVariant"/>
    </link>
    <media id="m_fontWeight" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="fontWeight"/>
      <bind role="start" component="m_fontWeight"/>
    </link>
    <media id="m_reusePlayer" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="reusePlayer"/>
      <bind role="start" component="m_reusePlayer"/>
    </link>
    <media id="m_playerLife" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="playerLife"/>
      <bind role="start" component="m_playerLife"/>
    </link>
    <media id="m_fontFamily" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="fontFamily"/>
      <bind role="start" component="m_fontFamily"/>
    </link>
    <media id="m_fontSize" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="fontSize"/>
      <bind role="start" component="m_fontSize"/>
    </link>
    <media id="m_style" src="card.png"/>
    <link xconnector="onEndAttributionStart">
      <bind role="onEndAttribution" component="m" interface="style"/>
      <bind role="start" component="m_style"/>
    </link>
  </body>
</ncl>
