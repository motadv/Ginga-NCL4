<?xml version="1.0" encoding="UTF-8"?>
<!-- Nested documents Feature bundle: an NCL media presents a whole document, whose nodes are ordinary
     topics under the media's wire path, and whose body-port transition is the media's area transition
     (A.3.5 pp.112-114, A.3.9 p.129; ADR nested-ncl-documents). -->
<ncl id="e2eNested" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="childRegion" left="5%" top="10%" width="40%" height="40%" zIndex="1" />
            <region id="redRegion" left="55%" top="10%" width="40%" height="40%" zIndex="1" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descDocument" region="childRegion" />
            <descriptor id="descRed" region="redRegion" />
        </descriptorBase>
        <connectorBase>
            <causalConnector id="onBeginStart">
                <simpleCondition role="onBegin" />
                <simpleAction role="start" />
            </causalConnector>
        </connectorBase>
    </head>
    <body>
        <port id="pDocument" component="document" />
        <!-- aChild is the media's area for the child port pChild: its start is that area's start
             (A.3.5 pp.112-113). -->
        <media id="document" src="child.ncl" descriptor="descDocument">
            <area id="aChild" label="pChild" />
        </media>
        <media id="red" src="shared/image-1.png" descriptor="descRed" />

        <link id="lChildBeginsRed" xconnector="onBeginStart">
            <bind role="onBegin" component="document" interface="aChild" />
            <bind role="start" component="red" />
        </link>
    </body>
</ncl>
