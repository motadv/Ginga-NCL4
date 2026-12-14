<?xml version="1.0" encoding="UTF-8"?>
<ncl id="app" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
  <head>
    <regionBase>
      <region id="outer" left="10" top="10%" width="40%" height="300">
        <region id="half" left="50%" top="20" height="50%"/>
        <region id="tenth" left="10%" width="30%">
          <region id="deep" left="10%" width="30%" right="5" top="10%"/>
        </region>
        <region id="corner" right="10%" bottom="30" width="50%" height="20%"/>
        <region id="fill"/>
      </region>
    </regionBase>
    <descriptorBase>
      <descriptor id="dHalf" region="half"/>
      <descriptor id="dDeep" region="deep"/>
      <descriptor id="dCorner" region="corner"/>
      <descriptor id="dFill" region="fill"/>
    </descriptorBase>
  </head>
  <body id="main">
    <media id="mHalf" src="h.png" descriptor="dHalf"/>
    <media id="mOwn" src="o.png" descriptor="dHalf">
      <property name="left" value="25%"/>
    </media>
    <media id="mDeep" src="d.png" descriptor="dDeep"/>
    <media id="mCorner" src="c.png" descriptor="dCorner"/>
    <media id="mFill" src="f.png" descriptor="dFill"/>
  </body>
</ncl>
