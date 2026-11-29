"""Bounded policy reducer; callers must independently establish input facts."""
FAMILIES={'interface':'sans','machine':'mono','documentation':'text'}
def step(model,state,event,values):
    out=dict(state)
    if model=='typography' and event=='Select':
        accepted=values['pinned']=='yes' and FAMILIES.get(values['role'])==values['family']
        if accepted:out.update(selected='yes',**values)
    elif model=='design-system' and event=='Admit':
        accepted=all(values[k]=='yes' for k in ('current','verified','reviewed'))
        if accepted:out.update(stage='admitted',**values)
    else:raise ValueError('unknown policy event')
    return out,accepted
