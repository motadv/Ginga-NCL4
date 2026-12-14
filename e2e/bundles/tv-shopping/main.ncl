<?xml version="1.0" encoding="UTF-8"?>
<!-- TV shopping, the NCLua-driven app's Integration bundle: a live shopping show with an NCLua shop on top of it
     (docs/architecture/06-runtime.md).

     The show plays full screen. While a product is on show, PRESS RED TO SHOP sits bottom right.
     RED opens the shop: the show shrinks to the top right corner, a category panel appears on the left
     and an NCLua carousel in the middle. In the shop:
       ENTER on a category      the carousel shows that category's product
       ENTER on the carousel    the carousel's script takes the keys: arrows choose, ENTER buys
       BACK                     the keys go back to the document
       GREEN                    checkout with the basket's total, or a hint if the basket is empty
       BACK again               closes the shop, and the show fills the screen again

     The body has two parts: the show with its offer, and the shop, a context that RED starts and BACK
     stops as a whole (A.4.3.3-A.4.3.4 pp.185-186). The connectors live in connectors.ncl. -->
<ncl id="tvShopping" xmlns="http://www.ncl.org.br/NCL4.0/MainDTVProfile">
    <head>
        <regionBase>
            <!-- The show and its offer. -->
            <region id="showRegion" left="0%" top="0%" width="100%" height="100%" zIndex="1" />
            <region id="offerRegion" left="65%" top="80%" width="32.5%" height="10%" zIndex="2" />
            <!-- The shop's panel, a column on the left. -->
            <region id="headerRegion" left="2.5%" top="5%" width="20%" height="12.5%" zIndex="2" />
            <region id="footwearRegion" left="2.5%" top="20%" width="20%" height="12.5%" zIndex="2" />
            <region id="lightingRegion" left="2.5%" top="35%" width="20%" height="12.5%" zIndex="2" />
            <region id="furnitureRegion" left="2.5%" top="50%" width="20%" height="12.5%" zIndex="2" />
            <region id="legendRegion" left="2.5%" top="65%" width="20%" height="12.5%" zIndex="2" />
            <!-- The scripts' canvases, in pixels so they are 560 x 420 on any screen (D.4.2 p.364). -->
            <region id="carouselRegion" left="25%" top="20%" width="560" height="420" zIndex="2" />
            <region id="checkoutRegion" left="25%" top="20%" width="560" height="420" zIndex="3" />
            <!-- The toasts under the carousel. -->
            <region id="toastRegion" left="25%" top="82.5%" width="37.5%" height="10%" zIndex="3" />
        </regionBase>
        <descriptorBase>
            <descriptor id="descShow" region="showRegion" />
            <descriptor id="descOffer" region="offerRegion" />
            <descriptor id="descHeader" region="headerRegion" />
            <descriptor id="descLegend" region="legendRegion" />
            <!-- Focus: the carousel has the lowest focusIndex, so it takes Focus when the shop opens; the
                 categories are a column to its left, and each moves right to it (A.3.13 p.140). -->
            <descriptor id="descCarousel" focusBorderColor="white" region="carouselRegion" focusIndex="1" moveLeft="2" />
            <descriptor id="descFootwear" focusBorderColor="white" region="footwearRegion" focusIndex="2" moveDown="3" moveRight="1" />
            <descriptor id="descLighting" focusBorderColor="white" region="lightingRegion" focusIndex="3" moveUp="2" moveDown="4" moveRight="1" />
            <descriptor id="descFurniture" focusBorderColor="white" region="furnitureRegion" focusIndex="4" moveUp="3" moveRight="1" />
            <descriptor id="descCheckout" region="checkoutRegion" />
            <!-- A toast ends on its own after 2 s (A.3.11 p.136). -->
            <descriptor id="descToast" region="toastRegion" explicitDur="2s" />
        </descriptorBase>
        <connectorBase>
            <importBase alias="conn" documentURI="connectors.ncl" />
        </connectorBase>
    </head>
    <body>
        <port id="pShow" component="show" />
        <media id="settings" type="application/x-ginga-settings">
            <!-- currentFocus follows Focus, so BACK returns Focus to the carousel that held it (A.3.5 p.114, A.3.13 p.141). -->
            <property name="application.currentFocus" />
            <property name="application.currentKeyMaster" />
        </media>

        <!-- The live show, 60 s, one time anchor per product on show (A.3.6 pp.117-118). bounds is
             declared for the sets that move it; its value still comes from the region (A.3.6 p.119). -->
        <media id="show" src="shared/shop-show.mp4" descriptor="descShow">
            <area id="segSneakers" begin="2s" end="8s" />
            <area id="segLamp" begin="10s" end="38s" />
            <area id="segSofa" begin="40s" end="54s" />
            <property name="bounds" />
        </media>
        <media id="offer" src="shared/shop-offer.png" descriptor="descOffer" />

        <!-- A segment's begin shows the offer and puts its product in the carousel, even before the shop is
             open; any segment's end hides the offer (A.3.9 p.129 Table A.23, A.4.5 p.187). -->
        <link id="lSegSneakersOffersSneakers" xconnector="conn#onBeginStartSet">
            <linkParam name="value" value="sneakers" />
            <bind role="onBegin" component="show" interface="segSneakers" />
            <bind role="start" component="offer" />
            <bind role="set" component="shop" interface="product" />
        </link>
        <link id="lSegLampOffersLamp" xconnector="conn#onBeginStartSet">
            <linkParam name="value" value="lamp" />
            <bind role="onBegin" component="show" interface="segLamp" />
            <bind role="start" component="offer" />
            <bind role="set" component="shop" interface="product" />
        </link>
        <link id="lSegSofaOffersSofa" xconnector="conn#onBeginStartSet">
            <linkParam name="value" value="sofa" />
            <bind role="onBegin" component="show" interface="segSofa" />
            <bind role="start" component="offer" />
            <bind role="set" component="shop" interface="product" />
        </link>
        <link id="lSegEndHidesOffer" xconnector="conn#onAnyEndStop">
            <bind role="onEnd" component="show" interface="segSneakers" />
            <bind role="onEnd" component="show" interface="segLamp" />
            <bind role="onEnd" component="show" interface="segSofa" />
            <bind role="stop" component="offer" />
        </link>

        <!-- RED on the offer opens the shop in its place (A.3.18 Table A.29, A.4.3.3 p.185). -->
        <link id="lKeyRedOpensShop" xconnector="conn#onKeyStartStop">
            <linkParam name="key" value="RED" />
            <bind role="onSelection" component="offer" />
            <bind role="start" component="shop" />
            <bind role="stop" component="offer" />
        </link>

        <!-- While the shop is open, the show plays in the top right corner (A.3.14 pp.141-142). -->
        <link id="lShopBeginMovesShowToCorner" xconnector="conn#onBeginSetOver1s">
            <linkParam name="value" value="70%,5%,27.5%,27.5%" />
            <bind role="onBegin" component="shop" />
            <bind role="set" component="show" interface="bounds" />
        </link>
        <link id="lShopEndMovesShowToFullScreen" xconnector="conn#onEndSetOver1s">
            <linkParam name="value" value="0%,0%,100%,100%" />
            <bind role="onEnd" component="shop" />
            <bind role="set" component="show" interface="bounds" />
        </link>

        <!-- Starting the shop starts what its presentation ports map; product reaches the carousel's
             product, so the show can set it whether the shop is open or not (A.3.6 p.118, A.4.3.3 p.185). -->
        <context id="shop">
            <port id="pHeader" component="header" />
            <port id="pFootwear" component="footwear" />
            <port id="pLighting" component="lighting" />
            <port id="pFurniture" component="furniture" />
            <port id="pLegend" component="legend" />
            <port id="pCarousel" component="carousel" />
            <port id="product" component="carousel" interface="product" />

            <!-- The panel: a header, three categories and the key legend. -->
            <media id="header" src="shared/shop-header.png" descriptor="descHeader" />
            <media id="footwear" src="shared/shop-footwear.png" descriptor="descFootwear" />
            <media id="lighting" src="shared/shop-lighting.png" descriptor="descLighting" />
            <media id="furniture" src="shared/shop-furniture.png" descriptor="descFurniture" />
            <media id="legend" src="shared/shop-legend.png" descriptor="descLegend" />

            <!-- The carousel script and what the document sees of it (A.4.5 pp.187-188):
                   product      the product it shows, set by the document
                   buy          an area the script starts and stops at each purchase
                   basketEmpty  "true" or "false", computed by the script when read
                   total        the basket's total, computed by the script when read -->
            <media id="carousel" src="scripts/carousel.lua" descriptor="descCarousel">
                <area id="buy" label="buy" />
                <property name="product" />
                <property name="basketEmpty" />
                <property name="total" />
            </media>
            <!-- The checkout screen, a second script that draws the total a set gives it (A.4.5 p.187). -->
            <media id="checkout" src="scripts/checkout.lua" descriptor="descCheckout">
                <property name="total" />
            </media>
            <media id="added" src="shared/shop-added.png" descriptor="descToast" />
            <media id="empty" src="shared/shop-empty.png" descriptor="descToast" />

            <!-- ENTER on a category puts its product in the carousel (A.3.13 p.141, A.4.5 p.187). -->
            <link id="lFootwearSelectedShowsSneakers" xconnector="conn#onSelectionSet">
                <linkParam name="value" value="sneakers" />
                <bind role="onSelection" component="footwear" />
                <bind role="set" component="carousel" interface="product" />
            </link>
            <link id="lLightingSelectedShowsLamp" xconnector="conn#onSelectionSet">
                <linkParam name="value" value="lamp" />
                <bind role="onSelection" component="lighting" />
                <bind role="set" component="carousel" interface="product" />
            </link>
            <link id="lFurnitureSelectedShowsSofa" xconnector="conn#onSelectionSet">
                <linkParam name="value" value="sofa" />
                <bind role="onSelection" component="furniture" />
                <bind role="set" component="carousel" interface="product" />
            </link>

            <!-- The end of a purchase shows ADDED TO BASKET (A.4.5 p.187, A.3.9 p.129 Table A.23). -->
            <link id="lBuyEndShowsAdded" xconnector="conn#onEndStart">
                <bind role="onEnd" component="carousel" interface="buy" />
                <bind role="start" component="added" />
            </link>

            <!-- GREEN asks the script basketEmpty: if false, the checkout opens with the script's total;
                 if true, the empty-basket hint shows instead (A.4.5 p.188, A.3.9 p.132). -->
            <link id="lKeyGreenIfBasketFullOpensCheckout" xconnector="conn#onKeyIfFalseStartSet">
                <linkParam name="key" value="GREEN" />
                <bind role="onSelection" component="carousel" />
                <bind role="tested" component="carousel" interface="basketEmpty" />
                <bind role="start" component="checkout" />
                <bind role="set" component="checkout" interface="total" />
                <bind role="source" component="carousel" interface="total" />
            </link>
            <link id="lKeyGreenIfBasketEmptyShowsEmpty" xconnector="conn#onKeyIfTrueStart">
                <linkParam name="key" value="GREEN" />
                <bind role="onSelection" component="carousel" />
                <bind role="tested" component="carousel" interface="basketEmpty" />
                <bind role="start" component="empty" />
            </link>

            <!-- BACK, with the document holding the keys, closes the shop: stopping the context stops
                 everything in it (A.3.13 p.141, A.4.3.4 p.186). -->
            <link id="lKeyBackClosesShop" xconnector="conn#onKeyStop">
                <linkParam name="key" value="BACK" />
                <bind role="onSelection" component="carousel" />
                <bind role="stop" component="shop" />
            </link>
        </context>
    </body>
</ncl>
