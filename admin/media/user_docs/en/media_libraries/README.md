# Media libraries

The images and files used by the site: what is uploaded here is chosen in
the fields of images and files of the other records (the cover of a page, the
pictures of a gallery…).

![The media library](images/listing.png)

- **Upload**: drag the files into the area at the top, or choose them.
- **Folders** keep the files in order; a file may be moved between them.
- An image may be **cropped** in the sizes the site uses, from its detail.
- A file in use by a record cannot be deleted until it is replaced there.

## Checks and SVG

Every file is **checked** in the browser before it is sent — a file refused
never leaves the machine, and the reason is said — and again on the server,
which never trusts the browser. An archive (`.zip`, `.tar`) is opened and each
of its files checked; a size out of the limits is refused.

An **SVG** is accepted when it has no script, events (`onload`, `onclick`…),
`foreignObject`, animations, external references, DOCTYPE or entities, and
fits the limits (of size, elements, depth, pixels). Passing, it is
**rewritten** clean and served with headers that stop any script in it.

## In the text editor

In the image panel of the editor of a text (of a page, of a post), the tab
**Site library** lists the images here, with the search; an image sent by the
panel comes here, checked the same way.
