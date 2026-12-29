// The static assets in this directory come from swagger-ui-dist 5.36.0.
window.onload = function () {
  window.ui = SwaggerUIBundle({
    url: "simple_bank.swagger.json",
    dom_id: "#swagger-ui",
    deepLinking: true,
    validatorUrl: null,
    presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
    plugins: [SwaggerUIBundle.plugins.DownloadUrl],
    layout: "StandaloneLayout"
  })
}
