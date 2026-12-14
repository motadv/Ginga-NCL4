-- Counts the sets it hears and writes the count to its own document's "target", so two players
-- sharing one src but keeping separate state show separate counts.
local count = 0
event.register(function(evt)
  if evt.type == 'attribution' and evt.name == 'go' and evt.action == 'start' then
    count = count + 1
    event.post({class='edit', command='setPropertyValue', nodeId='target', propertyId='count', value=count})
  end
end)
