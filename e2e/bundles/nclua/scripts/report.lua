-- Posts a user record of each event the script hears, for the posts topic (ADR nclua):
-- type/action/label, or type/action/name=value for an attribution (D.5.5 pp.385-386).
return function(evt)
    local heard = evt.type .. '/' .. evt.action .. '/' .. (evt.label or evt.name)
    if evt.value then
        heard = heard .. '=' .. evt.value
    end
    event.post('out', {class = 'user', heard = heard})
end
