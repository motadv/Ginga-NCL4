-- total is a Lua attribute no NCL set reaches; the script raises it on the attribution of go.
total = 0
event.register(function(evt)
  if evt.type == 'attribution' and evt.name == 'go' and evt.action == 'start' then
    total = 14
  end
end)
