-- While luaKeys holds key control, the script hears each key as a D.5.3 key event and posts it back as
-- heard=<type>/<key>, so the posts topic shows which keys reached it (ABNT NBR 25608 D.5.3 p.385).
event.register(function(evt)
    event.post('out', {class = 'user', heard = evt.type .. '/' .. evt.key})
end, 'key')
