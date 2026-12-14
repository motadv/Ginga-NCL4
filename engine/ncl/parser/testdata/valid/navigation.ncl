<?xml version="1.0" encoding="ISO-8859-1"?>
<ncl id="navigationApp" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <region id="mainRegion" width="100%" height="100%" zIndex="1" />
        </regionBase>

        <descriptorBase>
            <descriptor id="descNav" region="mainRegion"
                moveUp="descUp" moveDown="descDown"
                moveLeft="descLeft" moveRight="descRight"
                selBorderColor="green" />
        </descriptorBase>
    </head>

    <body>
        <port id="pEntry" component="navMedia" />

        <media id="navMedia" src="media/button.png" descriptor="descNav" />
    </body>
</ncl>
