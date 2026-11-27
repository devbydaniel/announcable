// toggle the visibility of fields
document.addEventListener("alpine:init", () => {
  Alpine.data(
    "form",
    (
      textWebsiteOverrideIsChecked = false,
      hideCtaIsChecked = false,
      ctaLabelOverrideIsChecked = false,
      ctaUrlOverrideIsChecked = false,
      mediaType,
    ) => ({
      textWebsiteOverrideIsChecked,
      hideCtaIsChecked,
      ctaLabelOverrideIsChecked,
      ctaUrlOverrideIsChecked,
      mediaType,
      mediaLink: "",
      embedUrl: "",
      // resolve the embed URL server-side so the preview matches the widget and release page
      latestLink: "",
      updateEmbed: async function (link) {
        const requested = link.trim();
        this.latestLink = requested;
        let embedUrl = "";
        if (requested) {
          try {
            const res = await fetch(
              "/release-notes/media-embed?url=" + encodeURIComponent(requested),
            );
            if (res.ok) embedUrl = (await res.text()).trim();
          } catch {
            // leave embedUrl empty
          }
        }
        // ignore stale responses if the link changed in the meantime
        if (requested !== this.latestLink) return;
        this.mediaLink = requested;
        this.embedUrl = embedUrl;
      },
      onSubmitError: function (event) {
        toastError(event.detail.xhr.response);
      },
      onSubmitSuccess: function () {
        toastSuccess("Release note updated");
      },
    }),
  );
});

// submit form
document.getElementById("submit-button").addEventListener("click", () => {
  document.getElementById("form").requestSubmit();
});
