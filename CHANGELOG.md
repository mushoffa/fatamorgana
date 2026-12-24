# Changelog

All notable changes to this project will be documented in this file. See [standard-version](https://github.com/conventional-changelog/standard-version) for commit guidelines.

## [0.11.1](https://github.com/mushoffa/fatamorgana/compare/v0.11.0...v0.11.1) (2026-12-24)



### Features

* **image:** Add support on .bmp image file ([18b05b8](https://github.com/mushoffa/fatamorgana/commit/18b05b85cc884a4d199848bd8b9ae5dad7a95f64))


### Bug Fixes

* **metrics:** Change assertion value on mask function to black(ink) ([12e5421](https://github.com/mushoffa/fatamorgana/commit/12e54215b507b3b3620291dda6bc6292a126907b))
* **metrics:** Make the polarity explicit in pseudoRecall, add function before thinning ([6990c6b](https://github.com/mushoffa/fatamorgana/commit/6990c6b0a9654f996f70bc592b9e17c8aa01e4b3))


### Tests

* **metrics:** Add ink is positive unit test ([a868bf1](https://github.com/mushoffa/fatamorgana/commit/a868bf15d065c047fde499da9263a17b6b967185))
* **metrics:** Add polarity unit test for inkSkeleton function ([f9b29fd](https://github.com/mushoffa/fatamorgana/commit/f9b29fd3ebd76743bd2c065c565724bb25cded3d))

## [0.11.0](https://github.com/mushoffa/fatamorgana/compare/v0.10.0...v0.11.0) (2026-12-21)


### Breaking Changes

* **image:** Image.Monochrome and Image.MonochromeAdaptive
are no longer available, use Image.Binary instead. ([f559ddb](https://github.com/mushoffa/fatamorgana/commit/f559ddbd91b4660a0b1dfea50db982bd6e3ff7a0))
* **image:** Go.mod now requires Go 1.26.0 (was 1.22.3), the
minimum for golang.org/x/image v0.49.0. ([57e1dd6](https://github.com/mushoffa/fatamorgana/commit/57e1dd625c7a431cda0d81fb47a2002498c1680b))



### Features

* **image:** **BREAKING** Remove Monochrome method ([f559ddb](https://github.com/mushoffa/fatamorgana/commit/f559ddbd91b4660a0b1dfea50db982bd6e3ff7a0))
* **image:** **BREAKING** Add support on .tiff or .tif image file ([57e1dd6](https://github.com/mushoffa/fatamorgana/commit/57e1dd625c7a431cda0d81fb47a2002498c1680b))
* **threshold:** Add NICK adaptive thresholding ([148c33c](https://github.com/mushoffa/fatamorgana/commit/148c33c6a7a5c8cda817edcd867dd55d28522977))


### Bug Fixes

* **image:** Return ErrUnsupportedFormat instead of panicking on Save ([72087aa](https://github.com/mushoffa/fatamorgana/commit/72087aa269d76e4ec1225770e8306d263004214f))
* **metrics:** Correct DRD for partial blocks and uniform ground truth ([2635f76](https://github.com/mushoffa/fatamorgana/commit/2635f76b34708750fc5385e6ff648fe0b5f4e532))
* **metrics:** Compute p-FM from unrounded precision ([2618115](https://github.com/mushoffa/fatamorgana/commit/2618115e64f3bd0070302c3d34454955c8814eea))


### Performance Improvements

* **threshold:** Reduce Sauvola memory use with sliding window sums ([3e35b61](https://github.com/mushoffa/fatamorgana/commit/3e35b616f16c9db4b8ee9a59a332678d749b02dc))


### Tests

* **threshold:** Add unit test for NICK adaptive thresholding ([29ee99e](https://github.com/mushoffa/fatamorgana/commit/29ee99eafe8cc1726d219d255965d618bbbd149a))

## [0.10.0](https://github.com/mushoffa/fatamorgana/compare/v0.9.0...v0.10.0) (2026-12-20)


### Breaking Changes

* **grayscale:** Image.Grayscale and Image.Binary now take a
grayscale.Method instead of a grayscale.MethodType, and
Image.Grayscale now returns (*GrayImage, error) instead of *GrayImage.
- Callers must handle the error from Image.Grayscale. Image.Binary
  already returned an error and now passes it through.
- Replace grayscale.MethodType values with grayscale.Method constants,
  for example grayscale.Luma709.
- grayscale.MethodType and its per-pixel Convert method are removed;
  use grayscale.Convert(image, method), which converts a whole image. ([02d99a7](https://github.com/mushoffa/fatamorgana/commit/02d99a726fcd17f461e4086e2fa3884405abbb8e))



### Features

* **image:** Add HeatMap with selectable color palettes ([3d22d8c](https://github.com/mushoffa/fatamorgana/commit/3d22d8c99e2e9b7030fedbf54f16d09410750ca3))
* **grayscale:** **BREAKING** Replace MethodType with a whole-image Convert API ([02d99a7](https://github.com/mushoffa/fatamorgana/commit/02d99a726fcd17f461e4086e2fa3884405abbb8e))

## [0.9.0](https://github.com/mushoffa/fatamorgana/compare/v0.8.0...v0.9.0) (2026-12-16)


### Breaking Changes

* **image:** Image.Grayscale now returns *GrayImage instead of
*Image, and Image.Inverse is removed. Use GrayImage.Inverse or
BinaryImage.Inverse instead. Encoding an image with an unknown format
now returns ErrUnsupportedFormat instead of panicking. ([b2f056b](https://github.com/mushoffa/fatamorgana/commit/b2f056b5c1beaca4d5374208cbf1d63b3a27caa6))
* **image:** Image.Binary(method) is now
Image.Binary(method, algorithm) and returns (*BinaryImage, error).
Pass nil as the algorithm to keep the previous Otsu behavior. ([29e1b13](https://github.com/mushoffa/fatamorgana/commit/29e1b131265a08dfd7e410f4a0b09bd68adaab2e))



### Features

* **thinning:** Add Zhang-Suen thinning algorithm ([cfeb8e3](https://github.com/mushoffa/fatamorgana/commit/cfeb8e3b9cdcbe72a546aaec705424d6a185977e))
* **metrics:** Add binary image evaluation metrics ([5fe19dd](https://github.com/mushoffa/fatamorgana/commit/5fe19dd817cba96bcd7cafcdda2e586b5917053b))
* **image:** **BREAKING** Add GrayImage and BinaryImage types ([b2f056b](https://github.com/mushoffa/fatamorgana/commit/b2f056b5c1beaca4d5374208cbf1d63b3a27caa6))
* **image:** **BREAKING** Add Binary methods with interchangable threshold algorithms ([29e1b13](https://github.com/mushoffa/fatamorgana/commit/29e1b131265a08dfd7e410f4a0b09bd68adaab2e))
* **image:** Add Save method on GrayImage ([8ca5066](https://github.com/mushoffa/fatamorgana/commit/8ca5066b5fedf09b79bbe28babebf5638f182a1f))

## [0.8.0](https://github.com/mushoffa/fatamorgana/compare/v0.7.0...v0.8.0) (2026-11-05)



### Features

* **binarization:** Add Otsu binarization method ([f60c416](https://github.com/mushoffa/fatamorgana/commit/f60c41699b35208c40592c9546a9e36a714adc20))

## [0.7.0](https://github.com/mushoffa/fatamorgana/compare/v0.6.0...v0.7.0) (2026-10-23)


### Breaking Changes

* **histogram:** Histogram.HORIZONTAL and histogram.VERTICAL are now
histogram.Horizontal and histogram.Vertical. ([415c463](https://github.com/mushoffa/fatamorgana/commit/415c463668431650ead372f32f8beed1a80a9060))



### Features

* **histogram:** **BREAKING** Add Binary profile and rename axis constants ([415c463](https://github.com/mushoffa/fatamorgana/commit/415c463668431650ead372f32f8beed1a80a9060))
* **threshold:** Add Sauvola adaptive thresholding ([5989743](https://github.com/mushoffa/fatamorgana/commit/59897439d270b8eeb8ce816600adc021b6e5ad37))


### Tests

* **histogram:** Add Binary tests and benchmark ([829a87f](https://github.com/mushoffa/fatamorgana/commit/829a87fcdec9cd14f99fbac2f78a6d70ee90d913))
* **threshold:** Add Otsu unit tests and benchmarks ([73f38e5](https://github.com/mushoffa/fatamorgana/commit/73f38e5d40706787047a95176f88be92dfd87f6c))
* **threshold:** Add Sauvola unit tests and benchmark ([bdafb12](https://github.com/mushoffa/fatamorgana/commit/bdafb124399a79073abbbc88ab659775f8940a2e))

## [0.6.0](https://github.com/mushoffa/fatamorgana/compare/v0.5.0...v0.6.0) (2026-10-19)



### Features

* **threshold:** Add Otsu global thresholding ([83b6e2a](https://github.com/mushoffa/fatamorgana/commit/83b6e2a3f2dd1af0d5055243b6ddbeac56e932e9))
* **filter:** Add Savitzky-Golay filter ([9ebfc14](https://github.com/mushoffa/fatamorgana/commit/9ebfc143fe1a4856b00e463e53284af07eea9411))
* Add Version() to report the module version ([7fd5e6f](https://github.com/mushoffa/fatamorgana/commit/7fd5e6fe5cf073eda5d8d60dc406247489ccf6e3))

## [0.5.0](https://github.com/mushoffa/fatamorgana/compare/v0.4.0...v0.5.0) (2025-03-07)


### Features

* **type:** Change JPEG string extension type to .jpeg ([f4718c9](https://github.com/mushoffa/fatamorgana/commit/f4718c97a5813bed973d119c12a2e6cda6029f44))

## [0.4.0](https://github.com/mushoffa/fatamorgana/compare/v0.3.0...v0.4.0) (2025-03-04)


### Features

* **crop:** Add image crop function ([13f3fc9](https://github.com/mushoffa/fatamorgana/commit/13f3fc996cf4c05411ec695afcaf38d742c45a37))
* **histogram:** Add generate histogram function for monochrome image ([8b5c66e](https://github.com/mushoffa/fatamorgana/commit/8b5c66ebd439cd987295a25548989ef201c7cf64))

## [0.3.0](https://github.com/mushoffa/fatamorgana/compare/v0.2.0...v0.3.0) (2025-03-03)


### Features

* **image:** Add new image with extension type function ([71b5799](https://github.com/mushoffa/fatamorgana/commit/71b5799d7c3da916563069c04cf71e6054ecde84))

## [0.2.0](https://github.com/mushoffa/fatamorgana/compare/v0.1.0...v0.2.0) (2025-03-03)


### Features

* **image:** Add new function to return image.Image type ([304711a](https://github.com/mushoffa/fatamorgana/commit/304711a30cb63c8fa9cb90168284d19cc09b051e))

## 0.1.0 (2025-03-03)


### Features

* Add Image struct and conversion function ([c8aa268](https://github.com/mushoffa/fatamorgana/commit/c8aa2685d9299d02f34ab9e7389d861c48e1fb3d))
* Add image type enum list ([c04c6cc](https://github.com/mushoffa/fatamorgana/commit/c04c6ccd1b64ef4d21ef1be75e34480a8cafcb3a))
* **decoder:** Add image decoder reader function ([9c21b3d](https://github.com/mushoffa/fatamorgana/commit/9c21b3d1acdd18749faa361eea8cb75358cc8993))
* **encoder:** Add image encoder function ([1c955f1](https://github.com/mushoffa/fatamorgana/commit/1c955f1fbd7481f46c109228bc0c70524f87ccf1))
* **file:** Add image read/write function ([5d0549b](https://github.com/mushoffa/fatamorgana/commit/5d0549b673f6c3ded9bc0e5ffc0ad45e96ed3bb6))
* **grayscale:** Add common grayscale conversion algorithm methods ([b8ed820](https://github.com/mushoffa/fatamorgana/commit/b8ed8205b7732b5a5d1d59c0ebad05723242c432))
* **image:** Add MimeType and Format function ([0370425](https://github.com/mushoffa/fatamorgana/commit/037042523ecdef36f44063deef792f3a38b01c6b))


### Documentation

* Add LICENSE file ([5dcb10c](https://github.com/mushoffa/fatamorgana/commit/5dcb10c3e3da1ddbd09acf6c88e0f27310cfa459))


### Build System

* Add go.mod file ([dffd5a9](https://github.com/mushoffa/fatamorgana/commit/dffd5a9f7b0159b86e1a80ca340911608684b5f1))
