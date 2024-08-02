const style = (feature) => {
    if (feature.properties.type == 'escape_path') {
        return {
            color: "#FE0000",
            weight: 3,
            fillOpacity: 1,
            zIndex: 500
        }
    }
    else {
        return {
            color: "#A8A196",
            weight: 3,
            fillOpacity: 1,
            zIndex: 100
        }
    }
};