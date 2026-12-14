<?xml version="1.0" encoding="UTF-8"?>
<!--
  Nested regions (A.3.4 p.109): each frame sits inside its parent's frame, with
  percentages measured against the parent region and pixels used as written.
  The yellow item comes from lib/layout.ncl, grafted under the teal host by
  <importBase region> (A.3.12 p.137).
-->
<ncl id="nestedApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="outer" left="40" top="10%" width="55%" height="600" zIndex="1">
                <region id="half" left="50%" top="20" height="50%" zIndex="2" />
                <region id="tenth" left="10%" top="10%" width="30%" height="80%" zIndex="2">
                    <region id="deep" left="10%" right="10" top="50%" bottom="10%" zIndex="3" />
                </region>
                <region id="corner" right="5%" bottom="30" width="40%" height="20%" zIndex="3" />
            </region>
            <region id="host" left="65%" top="10%" width="30%" height="80%" zIndex="1" />
            <importBase alias="l" documentURI="lib/layout.ncl" region="host" />
        </regionBase>

        <descriptorBase>
            <descriptor id="dOuter" region="outer" />
            <descriptor id="dHalf" region="half" />
            <descriptor id="dTenth" region="tenth" />
            <descriptor id="dDeep" region="deep" />
            <descriptor id="dCorner" region="corner" />
            <descriptor id="dHost" region="host" />
            <descriptor id="dMenu" region="l#menu" />
            <descriptor id="dItem" region="l#item" />
        </descriptorBase>
    </head>

    <body>
        <port id="pOuter" component="outerBox" />
        <port id="pHalf" component="halfBox" />
        <port id="pTenth" component="tenthBox" />
        <port id="pDeep" component="deepBox" />
        <port id="pCorner" component="cornerBox" />
        <port id="pHost" component="hostBox" />
        <port id="pMenu" component="menuBox" />
        <port id="pItem" component="itemBox" />

        <media id="outerBox" src="media/outer.svg" descriptor="dOuter" />
        <media id="halfBox" src="media/half.svg" descriptor="dHalf" />
        <media id="tenthBox" src="media/tenth.svg" descriptor="dTenth" />
        <media id="deepBox" src="media/deep.svg" descriptor="dDeep" />
        <media id="cornerBox" src="media/corner.svg" descriptor="dCorner" />
        <media id="hostBox" src="media/host.svg" descriptor="dHost" />
        <media id="menuBox" src="media/outer.svg" descriptor="dMenu" />
        <media id="itemBox" src="media/item.svg" descriptor="dItem" />
    </body>
</ncl>
